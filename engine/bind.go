package engine

import (
	"context"
	"net"
	"net/netip"

	"sync"

	"github.com/amnezia-vpn/amneziawg-go/v3/conn"
)

// Each session has a single WARP peer. Only its UDP socket is scoped to
// the pre-VPN interface. Connect before any system routes change to fix
// the source address as well as the interface for the life of this peer.
type scopedBind struct {
	conn.StdNetBind
	config net.ListenConfig
	peer   netip.AddrPort
	mu     sync.Mutex
	socket *net.UDPConn
}

func (b *scopedBind) Open(port uint16) ([]conn.ReceiveFunc, uint16, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.socket != nil {
		return nil, 0, conn.ErrBindAlreadyOpen
	}
	network := "udp4"
	if b.peer.Addr().Is6() {
		network = "udp6"
	}
	dialer := net.Dialer{Control: b.config.Control, LocalAddr: &net.UDPAddr{Port: int(port)}}
	pc, err := dialer.DialContext(context.Background(), network, b.peer.String())
	if err != nil {
		return nil, 0, err
	}
	udp := pc.(*net.UDPConn)
	b.socket = udp
	read := func(packets [][]byte, sizes []int, eps []conn.Endpoint) (int, error) {
		n, err := udp.Read(packets[0])
		if err != nil {
			return 0, err
		}
		sizes[0] = n
		eps[0] = &conn.StdNetEndpoint{AddrPort: b.peer}
		return 1, nil
	}
	return []conn.ReceiveFunc{read}, uint16(udp.LocalAddr().(*net.UDPAddr).Port), nil
}
func (b *scopedBind) BatchSize() int       { return 1 }
func (b *scopedBind) SetMark(uint32) error { return nil }
func (b *scopedBind) Send(bufs [][]byte, ep conn.Endpoint) error {
	b.mu.Lock()
	sock := b.socket
	b.mu.Unlock()
	if sock == nil {
		return net.ErrClosed
	}
	if ep.DstToString() != b.peer.String() {
		return conn.ErrWrongEndpointType
	}
	for _, buf := range bufs {
		if _, err := sock.Write(buf); err != nil {
			return err
		}
	}
	return nil
}
func (b *scopedBind) Close() error {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.socket == nil {
		return nil
	}
	err := b.socket.Close()
	b.socket = nil
	return err
}
