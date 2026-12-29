package engine

import (
	"os"
	"sync"

	"github.com/amnezia-vpn/amneziawg-go/v3/tun"
)

// A WARP handshake, UDP socket and keys live in one AWG device. Its first
// packet source is a private netstack. Replace only the packet source after
// a verified trace, so the endpoint we tested is the one the Mac uses.
type handoffTun struct {
	tun.Device // initial netstack, immutable
	mu         sync.RWMutex
	host       tun.Device
	closed     bool
	events     chan tun.Event
	done       chan struct{}
}

func newHandoff(initial tun.Device) *handoffTun {
	return &handoffTun{Device: initial, events: make(chan tun.Event, 8), done: make(chan struct{})}
}

// Up is called explicitly once, after IpcSet. A synthetic netstack EventUp
// before IpcSet would otherwise open a second socket while configuring.
func (d *handoffTun) Events() <-chan tun.Event { return d.events }

func (d *handoffTun) attach(host tun.Device) error {
	d.mu.Lock()
	if d.closed || d.host != nil {
		d.mu.Unlock()
		host.Close()
		return os.ErrClosed
	}
	d.host = host
	d.mu.Unlock()
	go func() {
		defer close(d.events)
		for {
			select {
			case <-d.done:
				return
			case event, ok := <-host.Events():
				if !ok {
					return
				}
				select {
				case d.events <- event:
				case <-d.done:
					return
				}
			}
		}
	}()
	// Wake the reader blocked on the old stack. Read consumes that EOF.
	return d.Device.Close()
}

func (d *handoffTun) Read(bufs [][]byte, sizes []int, offset int) (int, error) {
	d.mu.RLock()
	host := d.host
	d.mu.RUnlock()
	if host == nil {
		n, err := d.Device.Read(bufs, sizes, offset)
		d.mu.RLock()
		host = d.host
		d.mu.RUnlock()
		if host == nil {
			return n, err
		}
	}
	return host.Read(bufs, sizes, offset)
}

func (d *handoffTun) Write(bufs [][]byte, offset int) (int, error) {
	d.mu.RLock()
	if d.closed {
		d.mu.RUnlock()
		return 0, os.ErrClosed
	}
	host := d.host
	if host == nil {
		defer d.mu.RUnlock()
		return d.Device.Write(bufs, offset)
	}
	d.mu.RUnlock()
	return host.Write(bufs, offset)
}

func (d *handoffTun) MTU() (int, error) {
	d.mu.RLock()
	host := d.host
	d.mu.RUnlock()
	if host == nil {
		return d.Device.MTU()
	}
	return host.MTU()
}

func (d *handoffTun) Close() error {
	d.mu.Lock()
	if d.closed {
		d.mu.Unlock()
		return nil
	}
	d.closed = true
	host := d.host
	close(d.done)
	d.mu.Unlock()
	if host == nil {
		close(d.events)
		return d.Device.Close()
	}
	return host.Close()
}
