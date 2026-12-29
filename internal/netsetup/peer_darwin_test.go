package netsetup

import (
	"net"
	"os"
	"path/filepath"
	"testing"
)

// The production channel is also a stream socket. Test both ends because
// the helper connects back to the waiting session, not the other way round.
func TestHelperPeerIdentity(t *testing.T) {
	dir, err := os.MkdirTemp("/tmp", "byebyerkn-test-")
	if err != nil {
		t.Fatal(err)
	}
	defer os.Remove(dir)
	addr := &net.UnixAddr{Name: filepath.Join(dir, "control"), Net: "unix"}
	listener, err := net.ListenUnix("unix", addr)
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()
	client, err := net.DialUnix("unix", nil, addr)
	if err != nil {
		t.Fatal(err)
	}
	defer client.Close()
	server, err := listener.AcceptUnix()
	if err != nil {
		t.Fatal(err)
	}
	defer server.Close()
	for _, c := range []*net.UnixConn{server, client} {
		uid, pid, err := Peer(c)
		if err != nil || int(uid) != os.Getuid() || pid != os.Getpid() {
			t.Fatalf("unexpected peer %d/%d (%v)", uid, pid, err)
		}
	}
}
