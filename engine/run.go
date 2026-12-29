// Package engine runs one macOS VPN session. Only the outer socket uses
// the pre-tunnel interface. Psiphon has a private WARP netstack upstream.
package engine

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/netip"
	"os"
	"path/filepath"
	"time"

	"github.com/alexus282/ByeByeRKN-macOS/awg"
	"github.com/alexus282/ByeByeRKN-macOS/internal/protocol"
	"github.com/alexus282/ByeByeRKN-macOS/probe"
	"github.com/alexus282/ByeByeRKN-macOS/store"
	"github.com/alexus282/ByeByeRKN-macOS/warp"
	"github.com/amnezia-vpn/amneziawg-go/v3/device"
	"github.com/amnezia-vpn/amneziawg-go/v3/tun"
)

type Options = protocol.Options
type Event = protocol.Event

// A lease belongs to one utun. The parent never passes an executable path
// or a command to the network helper.
type Lease struct {
	TunnelDialer net.Dialer
	File         *os.File
	Device       func() (tun.Device, error)
	VerifyDial   func(context.Context, string, string) (net.Conn, error)
	Release      func() error
}

type Network interface {
	Uplink(context.Context, netip.Addr) (net.ListenConfig, error)
	Open(context.Context, string, string, netip.Addr, int) (*Lease, error)
}

type Runner struct {
	Settings protocol.NetworkSettings
	origin   location
	Options
	Network     Network
	Store       *store.Store
	PsiphonPath string
	Emit        func(Event)
}

func (r *Runner) working(message string) {
	r.Emit(Event{State: "working", Text: message, OriginCountry: r.origin.country, OriginPoint: r.origin.point})
}

func (r *Runner) Run(ctx context.Context) error {
	if !r.Valid() || !r.Settings.Valid() {
		return errors.New("неизвестный режим или страна")
	}
	account := r.Store.Account()
	if account == nil {
		r.working("Регистрирую устройство в WARP…")
		client := warp.NewClient()
		client.Context = ctx
		a, err := client.Register()
		if err != nil {
			return errors.New("Не удалось зарегистрироваться в WARP. Проверьте сеть и повторите попытку")
		}
		if err = r.Store.SetAccount(a); err != nil {
			return err
		}
		account = a
	}
	p, err := probe.NewFromBase64(account.PrivateKey, account.PeerPublicKey, nil)
	if err == nil {
		p.Context = ctx
	}
	if err != nil {
		return err
	}
	delay := 3 * time.Second
	for ctx.Err() == nil {
		r.origin = location{}
		if r.Settings.Position != "off" {
			r.working("Определяю страну сети…")
			r.origin = originalLocation(ctx, r.Settings.Position)
			if ctx.Err() != nil {
				return nil
			}
		}
		scanner := probe.NewScanner(p)
		scanner.Context = ctx
		err = r.search(ctx, account, scanner)
		if ctx.Err() != nil {
			var cleanup *cleanupError
			if errors.As(err, &cleanup) {
				return cleanup
			}
			return nil
		}
		var lost *disconnected
		if !errors.As(err, &lost) || r.Settings.NoReconnect {
			return err
		}
		r.working(fmt.Sprintf("%s. Повтор через %d с", lost.Error(), int(delay.Seconds())))
		select {
		case <-ctx.Done():
			return nil
		case <-time.After(delay):
		}
		delay = min(delay*2, 30*time.Second)
	}
	return nil
}

type disconnected struct{ error }
type cleanupError struct{ error }

var errNoWarp = errors.New("нет ответа через WARP")

func (r *Runner) search(ctx context.Context, a *warp.WarpAccount, scanner *probe.Scanner) error {
	// Full VPN routes are down while selecting a new WARP peer.
	if err := r.Store.ApplyServerReset(); err != nil {
		return errors.New("Не удалось сбросить сохранённый сервер WARP")
	}
	retryMTU := true
	var attempted bool
	try := func(route store.Candidate) error {
		attempted = true
		return r.attempt(ctx, a, route, &retryMTU)
	}
	if last := r.Store.LastGood(); !r.Settings.FreshServer && last != nil && last.Matches(store.Settings{Obfuscation: r.Settings.Mask}) {
		r.working("Проверяю последний сервер WARP…")
		if err := try(*last); !errors.Is(err, errNoWarp) {
			return err
		}
		_ = r.Store.ForgetServer()
	}
	endpoints := probe.Sample(32)
	order := awg.AutoOrder
	if mask, ok := awg.ParseMask(r.Settings.Mask); ok {
		order = []awg.Mask{mask}
	}
	for _, mask := range order {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		r.working("Ищу сервер WARP · " + mask.String())
		hits := scanner.Scan(endpoints, []awg.Params{awg.NewParams(mask, "")}, nil)
		for _, hit := range hits[:min(len(hits), 3)] {
			if ctx.Err() != nil {
				return ctx.Err()
			}
			route := store.Candidate{Endpoint: hit.Endpoint, Params: hit.Params, RTTMs: hit.RTT.Milliseconds(), MTU: 1280}
			if err := try(route); !errors.Is(err, errNoWarp) {
				return err
			}
		}
	}
	if attempted {
		return &disconnected{errors.New("Проверка WARP не пройдена")}
	}
	return &disconnected{errors.New("Нет ответа на пробы WARP")}
}

func launchAWG(nic tun.Device, b *scopedBind, uapi string) (*device.Device, error) {
	d := device.NewDevice(nic, b, &device.Logger{Verbosef: device.DiscardLogf, Errorf: device.DiscardLogf})
	if err := d.IpcSet(uapi); err != nil {
		d.Close()
		return nil, errors.New("ошибка параметров AmneziaWG")
	}
	if err := d.Up(); err != nil {
		d.Close()
		return nil, errors.New("Не удалось открыть UDP для WARP")
	}
	return d, nil
}

func (r *Runner) attempt(ctx context.Context, a *warp.WarpAccount, route store.Candidate, retryMTU *bool) (result error) {
	if ctx.Err() != nil {
		return ctx.Err()
	}
	peer, err := netip.ParseAddrPort(route.Endpoint)
	if err != nil {
		return errNoWarp
	}
	cfg, err := r.Network.Uplink(ctx, peer.Addr())
	if err != nil {
		r.working("Нет исходящего маршрута к серверу WARP")
		return errNoWarp
	}
	uapi, err := RenderUAPI(a.PrivateKey, a.PeerPublicKey, peer.String(), route.Params)
	if err != nil {
		return err
	}

	chained := r.Provider == "psiphon"
	v4, v6 := a.AddressV4, a.AddressV6
	ip4, e4 := netip.ParseAddr(v4)
	ip6, e6 := netip.ParseAddr(v6)
	if e4 != nil || e6 != nil || !ip4.Is4() || !ip6.Is6() {
		return errors.New("некорректные адреса WARP")
	}
	link, err := r.preflight(ctx, route, peer, cfg, uapi, ip4, ip6, retryMTU)
	if err != nil {
		return err
	}
	core := link.core
	route.MTU = link.mtu
	info := routeInfo{origin: r.origin}
	if chained {
		info.upstream = link.exit
		v4, v6 = "192.0.2.2", "fd42:6279:6500::2"
	}
	if ctx.Err() != nil {
		core.Close()
		return ctx.Err()
	}
	r.working("WARP подтверждён · " + link.exit.Colo)
	r.working("Настраиваю VPN в macOS…")
	lease, err := r.Network.Open(ctx, v4, v6, peer.Addr(), link.mtu)
	if err != nil {
		core.Close()
		return err
	}
	defer func() {
		core.Close()
		if err := lease.Release(); err != nil {
			result = &cleanupError{err}
		}
	}()
	if lease.VerifyDial == nil {
		return errors.New("отсутствует проверка через utun")
	}
	trace := func(ctx context.Context) (Exit, error) { return tunnelTrace(ctx, lease.VerifyDial) }
	var exit Exit
	var telegram *telegramDevice
	var psi *psiphon
	if chained {
		if r.Region == "AUTO" {
			r.working("Сравниваю задержку и скорость серверов Psiphon…")
		} else {
			r.working("Подключаю Psiphon через WARP · " + r.Region + "…")
		}
		psi, err = startPsiphon(ctx, r.PsiphonPath, filepath.Dir(r.Store.Path()), r.Region, lease.File, link.stack.DialContext)
		if err != nil {
			return err
		}
		defer psi.close()
		exit, err = psi.wait(ctx, r.Region, trace)
		if err != nil {
			return err
		}
	} else {
		nic, err := lease.Device()
		if err != nil {
			return err
		}
		if r.Settings.TelegramProxy && lease.TunnelDialer.Control != nil {
			telegram = newTelegramDevice(ctx, nic)
			nic = telegram
		}
		if err = link.adapter.attach(nic); err != nil {
			return errors.New("Не удалось передать интерфейс macOS в WARP")
		}
		r.working("Проверяю трафик через VPN на Mac…")
		before := statsOf(core)
		exit, err = trace(ctx)
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if err != nil || !exit.Warp {
			after := statsOf(core)
			r.working(fmt.Sprintf("macOS · %s · ↑%d ↓%d байт", checkProblem(err), after.Tx-before.Tx, after.Rx-before.Rx))
			if err == nil {
				return errors.New("macOS направила запрос мимо WARP")
			}
			if after.Tx <= before.Tx {
				return errors.New("Трафик Mac не поступает в туннель")
			}
			return &disconnected{errors.New("WARP доступен, проверка macOS не прошла")}
		}
	}
	if ctx.Err() != nil {
		return ctx.Err()
	}
	if err := r.Store.SetLastGood(&route); err != nil {
		return err
	}
	if telegram != nil {
		telegram.start(filepath.Dir(r.Store.Path()), lease.TunnelDialer)
	}
	result = r.monitor(ctx, route, exit, info, core, psi, trace, lease.VerifyDial, telegram)
	// Remove the connected indication before potentially slow helper cleanup.
	if result != nil && ctx.Err() == nil {
		r.working("Соединение прервано…")
	}
	return result
}

func (r *Runner) monitor(ctx context.Context, route store.Candidate, exit Exit, info routeInfo, core *device.Device, psi *psiphon, trace func(context.Context) (Exit, error), verifyDial dialFunc, telegram *telegramDevice) error {
	started := time.Now()
	tick := time.NewTicker(time.Second)
	defer tick.Stop()
	ev := Event{State: "connected", DNS: r.Settings.DNS, Text: "Подключено", Endpoint: route.Endpoint, Mask: route.Params.Mask.String()}
	info.apply(&ev, exit)
	var sampled time.Time
	interval := time.Duration(r.Settings.CheckInterval) * time.Second
	if interval == 0 {
		interval = 30 * time.Second
	}
	nextCheck := started.Add(interval)
	type checkResult struct {
		exit Exit
		err  error
	}
	var checking <-chan checkResult
	warpDial := verifyDial
	var lastWarp, lastRoute latencySample
	var generation uint64
	if psi != nil {
		ready, region, gen := psi.state(r.Region)
		if !ready || gen != psi.verifiedGeneration {
			return &disconnected{errors.New("Потерян канал Psiphon")}
		}
		ev.Region = region
		generation = gen
		warpDial = psi.warpDial
	}
	// Do not block connection status or use the host dialer for the exit lookup.
	monitorCtx, stopMonitor := context.WithCancel(ctx)
	defer stopMonitor()
	measurements := sampleLoop(monitorCtx, func(c context.Context) latencySample { return measureWarp(c, warpDial) }, nil)
	var routeMeasurements <-chan latencySample
	if psi != nil {
		routeMeasurements = routeSamples(monitorCtx, verifyDial)
	}
	var result chan location
	lookedUp := exit.IP
	if r.Settings.Position == "" && lookedUp != "" && verifyDial != nil {
		result = make(chan location, 1)
		go func() { result <- approximate(monitorCtx, verifyDial, lookedUp) }()
	}
	for {
		if psi != nil {
			ready, _, gen := psi.state(r.Region)
			if !ready || gen != generation {
				return &disconnected{errors.New("Потерян канал Psiphon")}
			}
		}
		// HTTPS verification can take up to 8 seconds. Keep the one-second
		// traffic and latency render loop responsive while a check is in flight.
		if checking == nil && time.Now().After(nextCheck) {
			check := make(chan checkResult, 1)
			checking = check
			go func() {
				exit, err := trace(monitorCtx)
				check <- checkResult{exit, err}
			}()
		}
		select {
		case checked := <-checking:
			checking = nil
			if checked.err != nil || (psi == nil && !checked.exit.Warp) || (psi != nil && !psi.verified(r.Region, generation, checked.exit)) {
				return &disconnected{errors.New("Нет ответа через VPN")}
			}
			nextCheck = time.Now().Add(interval)
			info.apply(&ev, checked.exit)
		default:
		}
		select {
		case sample := <-measurements:
			lastWarp = sample
		default:
		}
		select {
		case sample := <-routeMeasurements:
			lastRoute = sample
		default:
		}
		select {
		case loc := <-result:
			if ev.IP == lookedUp && loc.country == ev.Country {
				ev.ExitPoint = loc.point
			}
		default:
		}
		raw, err := core.IpcGet()
		if err != nil {
			return &disconnected{errors.New("Прервано соединение WARP")}
		}
		stats := ParseIpcGet(raw)
		if stats.Handshake.IsZero() {
			return errNoWarp
		}
		now := time.Now()
		ev.RTT = lastWarp.current(now)
		if psi != nil {
			ev.PsiphonRTT = psi.relayRTT(generation, now)
			ev.RouteRTT = lastRoute.current(now)
		}
		ev.RateDown = byteRate(stats.Rx-ev.Rx, now.Sub(sampled))
		ev.RateUp = byteRate(stats.Tx-ev.Tx, now.Sub(sampled))
		ev.Rx, ev.Tx = stats.Rx, stats.Tx
		sampled = now
		ev.Seconds = int64(time.Since(started).Seconds())
		ev.TelegramStatus = telegram.status()
		r.Emit(ev)
		select {
		case <-ctx.Done():
			return nil
		case <-core.Wait():
			return &disconnected{errors.New("WARP остановлен")}
		case <-tick.C:
		}
	}
}

// Ignore initial totals, counter resets and the first sample after sleep.
func byteRate(delta int64, dt time.Duration) int64 {
	if dt < 100*time.Millisecond || dt > 15*time.Second || delta < 0 {
		return 0
	}
	return int64(float64(delta) / dt.Seconds())
}
