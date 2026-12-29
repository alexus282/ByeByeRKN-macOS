package probe

import (
	"context"
	"errors"
	"net"
	"testing"
	"time"

	"github.com/alexus282/ByeByeRKN-macOS/awg"
)

func TestScannerCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	p := &Probe{Context: ctx}
	if _, err := p.Probe(&net.UDPAddr{}, awg.Params{}, time.Second); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
	scanner := NewScanner(p)
	scanner.Context = ctx
	if hits := scanner.Scan([]string{"127.0.0.1:12345"}, []awg.Params{{}}, nil); len(hits) != 0 {
		t.Fatal("found a route after cancellation")
	}
}
