package engine

import (
	"context"
	"errors"
	"net"
	"os"
	"strings"
	"testing"
	"time"

	"golang.org/x/sys/unix"
)

// Exercise the actual macOS ConsoleClient in packet mode, but give it
// a private datagram socket pair instead of altering the host's network.
func TestMacPacketModeBootstrap(t *testing.T) {
	if os.Getenv("BYEBYERKN_NETWORK_TESTS") != "1" {
		t.Skip("set BYEBYERKN_NETWORK_TESTS=1 to enable local socket integration tests")
	}
	path := os.Getenv("PSIPHON_TEST_CLIENT")
	if path == "" {
		t.Skip("set PSIPHON_TEST_CLIENT for the macOS binary")
	}
	pair, err := unix.Socketpair(unix.AF_UNIX, unix.SOCK_DGRAM, 0)
	if err != nil {
		t.Fatal(err)
	}
	for _, fd := range pair {
		unix.CloseOnExec(fd)
	}
	defer unix.Close(pair[1])
	file := os.NewFile(uintptr(pair[0]), "test-utun")
	defer file.Close()
	ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
	defer cancel()
	requests := make(chan string, 1)
	p, err := startPsiphon(ctx, path, t.TempDir(), "AUTO", file, func(_ context.Context, network, addr string) (net.Conn, error) {
		select {
		case requests <- addr:
		default:
		}
		return nil, errors.New("stop at local test proxy")
	})
	if err != nil {
		t.Fatal(err)
	}
	defer p.close()
	select {
	case addr := <-requests:
		if !strings.HasSuffix(addr, ":443") {
			t.Fatal(addr)
		}
	case <-ctx.Done():
		t.Fatal("no bootstrap request")
	case <-p.done:
		t.Fatal("packet client stopped before contacting local proxy")
	}
}
