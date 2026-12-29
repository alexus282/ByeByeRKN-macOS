package engine

import (
	"bytes"
	"encoding/binary"
	"io"
	"testing"

	"github.com/amnezia-vpn/amneziawg-go/v3/tun"
)

type packetFixture struct {
	tun.Device
	packets [][]byte
	written []byte
	closed  int
}

func (f *packetFixture) Write(b [][]byte, offset int) (int, error) {
	if offset < 4 {
		return 0, io.ErrShortBuffer
	}
	f.written = bytes.Clone(b[0][offset:])
	return 1, nil
}
func (f *packetFixture) Read(b [][]byte, sizes []int, offset int) (int, error) {
	if len(f.packets) == 0 {
		return 0, io.EOF
	}
	sizes[0] = copy(b[0][offset:], f.packets[0])
	f.packets = f.packets[1:]
	return 1, nil
}
func (f *packetFixture) Close() error { f.closed++; return nil }
func TestTelegramUTUNAdapter(t *testing.T) {
	syn := make([]byte, 40)
	syn[0] = 0x45
	syn[9] = 6
	copy(syn[16:], []byte{149, 154, 167, 51})
	binary.BigEndian.PutUint16(syn[22:], 443)
	syn[33] = 2
	pass := bytes.Clone(syn)
	pass[9] = 17
	f := &packetFixture{packets: [][]byte{syn, pass}}
	d := newTelegramDevice(t.Context(), f)
	buf := make([]byte, 256)
	sizes := []int{0}
	if n, err := d.Read([][]byte{buf}, sizes, 16); n != 1 || err != nil || sizes[0] != 40 || !bytes.Equal(buf[16:56], pass) {
		t.Fatal("unrelated traffic blocked")
	}
	if len(d.pending) != 1 || !bytes.Equal(d.pending[0], syn) {
		t.Fatal("did not preserve Telegram SYN")
	}
	if n, err := (telegramOutput{f}).Write(pass); n != 40 || err != nil || !bytes.Equal(f.written, pass) {
		t.Fatal("wrong packet framing")
	}
	if d.status() != "loading" {
		t.Fatal("missing loading status")
	}
	d.Close()
	d.Close()
	if f.closed != 1 || d.ctx.Err() == nil || len(d.pending) != 0 {
		t.Fatal("device not cleaned up")
	}
}
