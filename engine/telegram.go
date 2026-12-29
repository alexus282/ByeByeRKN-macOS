package engine

import (
	"context"
	"io"
	"net"
	"sync"
	"time"

	"github.com/alexus282/ByeByeRKN-macOS/engine/mtproxy"
	"github.com/amnezia-vpn/amneziawg-go/v3/tun"
)

// macOS utun needs four bytes of headroom to write the address family.
// NativeTun.Write supplies those bytes and returns packets, not bytes.
type telegramOutput struct{ dev tun.Device }

func (w telegramOutput) Write(packet []byte) (int, error) {
	if len(packet) == 0 {
		return 0, io.ErrShortBuffer
	}
	buf := make([]byte, 4+len(packet))
	copy(buf[4:], packet)
	n, err := w.dev.Write([][]byte{buf}, 4)
	if err != nil {
		return 0, err
	}
	if n != 1 {
		return 0, io.ErrShortWrite
	}
	return len(packet), nil
}

// Only installed for opt-in standalone WARP. Nothing is exposed on a
// localhost port. Only recognized Telegram DC packets enter the router.
type telegramDevice struct {
	tun.Device
	ctx       context.Context
	cancel    context.CancelFunc
	mu        sync.RWMutex
	router    *mtproxy.Router
	loading   bool
	firstSyn  time.Time
	pending   [][]byte
	early     mtproxy.StartupFlows
	closeOnce sync.Once
	closeErr  error
}

func newTelegramDevice(parent context.Context, dev tun.Device) *telegramDevice {
	ctx, cancel := context.WithCancel(parent)
	return &telegramDevice{Device: dev, ctx: ctx, cancel: cancel, loading: true, early: make(mtproxy.StartupFlows)}
}

func (d *telegramDevice) start(dir string, dialer net.Dialer) {
	go func() {
		list := mtproxy.Load(d.ctx, dir, dialer)
		var router *mtproxy.Router
		if len(list) > 0 && d.ctx.Err() == nil {
			router, _ = mtproxy.New(d.ctx, list, 1280, telegramOutput{d.Device}, dialer)
		}
		d.mu.Lock()
		defer d.mu.Unlock()
		d.loading = false
		pending, early := d.pending, d.early
		d.pending, d.early = nil, nil
		if router == nil {
			return
		}
		if d.ctx.Err() != nil {
			router.Close()
			return
		}
		router.OnConfirmed = func(endpoint string) {
			if d.ctx.Err() == nil {
				mtproxy.Remember(dir, endpoint)
			}
		}
		d.router = router
		if time.Since(d.firstSyn) >= 2*time.Second {
			pending = nil
		}
		router.Start(early, pending)
	}()
}

func (d *telegramDevice) status() string {
	if d == nil {
		return ""
	}
	d.mu.RLock()
	defer d.mu.RUnlock()
	if d.loading {
		return "loading"
	}
	if d.router == nil {
		return "fallback"
	}
	return d.router.Status()
}

func (d *telegramDevice) handle(packet []byte) bool {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.router != nil {
		return d.router.Handle(packet)
	}
	// Only hold new Telegram connections briefly. Allow normal TCP retries
	// over WARP if the feed is slow or unavailable.
	accepting := len(d.pending) < 32 && (d.firstSyn.IsZero() || time.Since(d.firstSyn) < 2*time.Second)
	if !d.loading || !d.early.ShouldQueue(packet, accepting) {
		return false
	}
	if d.firstSyn.IsZero() {
		d.firstSyn = time.Now()
	}
	d.pending = append(d.pending, append([]byte(nil), packet...))
	return true
}

func (d *telegramDevice) Read(bufs [][]byte, sizes []int, offset int) (int, error) {
	// NativeTun.BatchSize is 1 on Darwin. Compact in place if a future
	// implementation or test device provides multiple packets.
	for {
		n, err := d.Device.Read(bufs, sizes, offset)
		kept := 0
		for i := 0; i < n; i++ {
			packet := bufs[i][offset : offset+sizes[i]]
			if d.handle(packet) {
				continue
			}
			if kept != i {
				copy(bufs[kept][offset:], packet)
				sizes[kept] = sizes[i]
			}
			kept++
		}
		if kept > 0 || err != nil || n == 0 {
			return kept, err
		}
	}
}

func (d *telegramDevice) Close() error {
	d.closeOnce.Do(func() {
		d.cancel()
		d.mu.Lock()
		r := d.router
		d.router = nil
		d.loading = false
		d.pending, d.early = nil, nil
		d.mu.Unlock()
		if r != nil {
			r.Close()
		}
		d.closeErr = d.Device.Close()
	})
	return d.closeErr
}
