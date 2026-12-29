package engine

import (
	"bufio"
	"bytes"
	"context"
	"crypto/rand"
	_ "embed"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"sync"
	"time"

	"github.com/alexus282/ByeByeRKN-macOS/internal/protocol"
)

// Public bootstrap material from the local Android PsiphonSession.kt.
//
//go:embed server-list.pub
var serverListKey string

const serverListURL = "https://s3.amazonaws.com//psiphon/web/mjr4-p23r-puwl/server_list_compressed"

func psiphonConfig(region, token string, port int) ([]byte, error) {
	if !protocol.ValidRegion(region) || len(token) != 64 || port < 1 || port > 65535 {
		return nil, errors.New("неверные настройки Psiphon")
	}
	if _, err := hex.DecodeString(token); err != nil {
		return nil, err
	}
	cfg := map[string]any{
		"PropagationChannelId": "FFFFFFFFFFFFFFFF", "SponsorId": "FFFFFFFFFFFFFFFF", "ClientVersion": "1",
		"ClientPlatform": "macOS", "RemoteServerListURLs": []map[string]string{{"URL": base64.StdEncoding.EncodeToString([]byte(serverListURL))}},
		"RemoteServerListSignaturePublicKey": serverListKey,
		"TunnelPoolSize":                     1, "PacketTunnelTunFileDescriptor": 3,
		"PacketTunnelTransparentDNSIPv4Address": "1.1.1.1",
		"DisableLocalHTTPProxy":                 true, "DisableLocalSocksProxy": true,
		"InproxyTunnelProtocolPreferProbability": 0.0, "InproxyTunnelProtocolSelectionProbability": 0.0,
		"UpstreamProxyURL": fmt.Sprintf("http://warp:%s@127.0.0.1:%d", token, port),
		"DisableTactics":   true,
	}
	if region != "AUTO" {
		cfg["EgressRegion"] = region
	} else {
		// Do not give the last exit a head start on a different network.
		cfg["EstablishTunnelServerAffinityGracePeriodMilliseconds"] = 0
	}
	return json.Marshal(cfg)
}

type notice struct {
	Type string `json:"noticeType"`
	Data struct {
		Count  int    `json:"count"`
		Micros int64  `json:"micros"`
		Region string `json:"serverRegion"`
	} `json:"data"`
}

type link struct {
	mu                sync.Mutex
	connected, exited bool
	region            string
	generation        uint64
	relay             latencySample
}

func (l *link) observe(n notice) {
	l.mu.Lock()
	defer l.mu.Unlock()
	switch n.Type {
	case "RelayRTT":
		if l.connected && !l.exited && l.region == n.Data.Region {
			l.relay = latencySample{}
			if n.Data.Micros > 0 && n.Data.Micros <= 5_000_000 {
				l.relay = latency(time.Duration(n.Data.Micros) * time.Microsecond)
			}
		}
	case "ConnectedServerRegion":
		if l.region != n.Data.Region {
			l.relay = latencySample{}
			l.generation++
		}
		l.region = n.Data.Region
	case "Tunnels", "Exiting":
		if n.Type == "Exiting" {
			l.exited = true
		}
		l.connected = n.Data.Count > 0 && !l.exited
		if !l.connected {
			l.relay = latencySample{}
			l.generation++
			l.region = ""
		}
	}
}

func (l *link) relayRTT(generation uint64, now time.Time) int64 {
	l.mu.Lock()
	defer l.mu.Unlock()
	if !l.connected || l.generation != generation {
		return 0
	}
	return l.relay.current(now)
}

func (l *link) state(requested string) (bool, string, uint64) {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.connected && !l.exited && (requested == "AUTO" || requested == l.region), l.region, l.generation
}

// A transient tunnel loss invalidates a successful HTTP response in flight.
func (l *link) verified(requested string, before uint64, exit Exit) bool {
	ready, _, gen := l.state(requested)
	return ready && gen == before && !exit.Warp && exit.Country != ""
}

type psiphon struct {
	link
	verifiedGeneration uint64 // session owner only
	warpDial           dialFunc
	done               chan struct{}
	cancel             context.CancelFunc
}

func (p *psiphon) close() { p.cancel(); <-p.done }

func startPsiphon(parent context.Context, path, dir, region string, fd *os.File, dial dialFunc) (*psiphon, error) {
	if dial == nil || fd == nil {
		return nil, errors.New("нет канала WARP для Psiphon")
	}
	var secret [32]byte
	if _, err := rand.Read(secret[:]); err != nil {
		return nil, err
	}
	token := hex.EncodeToString(secret[:])
	listener, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		return nil, err
	}
	config, err := psiphonConfig(region, token, listener.Addr().(*net.TCPAddr).Port)
	if err != nil {
		listener.Close()
		return nil, err
	}
	ctx, cancel := context.WithCancel(parent)
	server := &http.Server{
		Handler: warpConnect(token, dial), ReadHeaderTimeout: 5 * time.Second,
		IdleTimeout: 10 * time.Second, MaxHeaderBytes: 16384,
		BaseContext: func(net.Listener) context.Context { return ctx },
	}
	p := &psiphon{warpDial: dial, done: make(chan struct{}), cancel: cancel}
	// The bundled client reads the config via stdin. Only it receives
	// the utun descriptor (fd 3); the proxy credential never appears in argv.
	cmd := exec.CommandContext(ctx, path, "-config", "/dev/stdin", "-dataRootDirectory", filepath.Clean(dir))
	cmd.Dir = dir
	cmd.ExtraFiles = []*os.File{fd}
	cmd.Stdin = bytes.NewReader(config)
	cmd.Cancel = func() error { return cmd.Process.Signal(os.Interrupt) }
	cmd.WaitDelay = 3 * time.Second
	// Drain notices concurrently with Wait, even on a forced shutdown.
	pipeR, pipeW, err := os.Pipe()
	if err != nil {
		cancel()
		listener.Close()
		return nil, err
	}
	cmd.Stderr = pipeW
	if err := cmd.Start(); err != nil {
		cancel()
		listener.Close()
		pipeW.Close()
		pipeR.Close()
		return nil, fmt.Errorf("запуск Psiphon: %w", err)
	}
	pipeW.Close()
	go func() {
		if err := server.Serve(listener); err != nil && !errors.Is(err, http.ErrServerClosed) {
			cancel()
		}
	}()
	go func() {
		defer pipeR.Close()
		scanner := bufio.NewScanner(pipeR)
		scanner.Buffer(make([]byte, 4096), 2<<20)
		for scanner.Scan() {
			var n notice
			if json.Unmarshal(scanner.Bytes(), &n) == nil {
				p.observe(n)
			}
		}
		cancel()
	}()
	go func() {
		_ = cmd.Wait()
		p.observe(notice{Type: "Exiting"})
		cancel()
		server.Close()
		close(p.done)
	}()
	return p, nil
}

func (p *psiphon) wait(ctx context.Context, region string, trace func(context.Context) (Exit, error)) (Exit, error) {
	timeout, stop := context.WithTimeout(ctx, 60*time.Second)
	defer stop()
	for {
		ready, _, gen := p.state(region)
		if ready {
			if exit, err := trace(timeout); err == nil && timeout.Err() == nil && p.verified(region, gen, exit) {
				p.verifiedGeneration = gen
				return exit, nil
			}
		}
		select {
		case <-p.done:
			return Exit{}, errors.New("Psiphon завершил работу до проверки соединения")
		case <-timeout.Done():
			return Exit{}, errors.New("нет подтверждения выхода Psiphon за 60 с. Попробуйте другую страну")
		case <-time.After(300 * time.Millisecond):
		}
	}
}
