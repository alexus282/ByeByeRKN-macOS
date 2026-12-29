package engine

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/http"
	"testing"
	"time"
)

// net.Pipe is entirely in memory. An RTT check must never fall back to
// opening a host socket, even for the secondary Cloudflare address.
func TestLatencyUsesBoundDialer(t *testing.T) {
	var addresses []string
	sample := measureWarp(t.Context(), func(ctx context.Context, network, addr string) (net.Conn, error) {
		if network != "tcp4" {
			t.Fatal(network)
		}
		if _, ok := ctx.Deadline(); !ok {
			t.Fatal("unbounded dial")
		}
		addresses = append(addresses, addr)
		if len(addresses) == 1 {
			return nil, errors.New("unavailable")
		}
		// An in-memory pipe can complete in one clock tick on Windows.
		time.Sleep(2 * time.Millisecond)
		a, b := net.Pipe()
		b.Close()
		return a, nil
	})
	if sample.ms < 1 || len(addresses) != 2 || addresses[0] != "1.1.1.1:443" || addresses[1] != "1.0.0.1:443" {
		t.Fatal(sample, addresses)
	}
	if sample.current(sample.at.Add(13*time.Second)) != 0 || measureWarp(t.Context(), nil).ms != 0 {
		t.Fatal("stale measurement")
	}
}
func TestCancelledLatency(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	n := 0
	sample := measureWarp(ctx, func(context.Context, string, string) (net.Conn, error) {
		n++
		cancel()
		return nil, context.Canceled
	})
	if n != 1 || sample.ms != 0 {
		t.Fatal(n, sample)
	}
}
func TestRelayLatencyTracksActiveGeneration(t *testing.T) {
	var p link
	send := func(s string) {
		var n notice
		if err := json.Unmarshal([]byte(s), &n); err != nil {
			t.Fatal(err)
		}
		p.observe(n)
	}
	const de = `{"noticeType":"ConnectedServerRegion","data":{"serverRegion":"DE"}}`
	const up = `{"noticeType":"Tunnels","data":{"count":1}}`
	const sample = `{"noticeType":"RelayRTT","data":{"serverRegion":"DE","micros":42500}}`
	send(up)
	send(de)
	_, _, gen := p.state("AUTO")
	value := func() int64 { return p.relayRTT(gen, time.Now()) }
	send(sample)
	if value() != 43 {
		t.Fatal("missing or truncated relay RTT", value())
	}
	send(`{"noticeType":"RelayRTT","data":{"serverRegion":"GB","micros":199000}}`)
	if value() != 43 {
		t.Fatal("accepted another region")
	}
	send(`{"noticeType":"RelayRTT","data":{"serverRegion":"DE","micros":11000}}`)
	if value() != 11 || p.relayRTT(gen, time.Now().Add(13*time.Second)) != 0 {
		t.Fatal("no refresh or expiry")
	}
	send(`{"noticeType":"RelayRTT","data":{"serverRegion":"DE","micros":9223372036854775807}}`)
	if value() != 0 {
		t.Fatal("overflow accepted")
	}
	send(sample)
	send(`{"noticeType":"Tunnels","data":{"count":0}}`)
	send(sample)
	send(up)
	send(de)
	_, _, next := p.state("DE")
	if p.relayRTT(next, time.Now()) != 0 {
		t.Fatal("sample leaked from previous session")
	}
	send(sample)
	if value() != 0 || p.relayRTT(next, time.Now()) != 43 {
		t.Fatal("generation isolation failed")
	}
}

// Substitute a pair of in-memory pipes at the transport's TLS handoff.
// This exercises net/http's real timing callbacks without opening any ports.
func TestRouteLatency(t *testing.T) {
	for _, tc := range []struct {
		name, primary, backup string
		want, retry           bool
	}{
		{"complete route", "off", "off", true, false},
		{"unexpected WARP exit", "on", "off", false, false},
		{"backup", "unknown", "off", true, true},
		{"unverified", "unknown", "unknown", false, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			requests := make(chan string, 4)
			transport := &http.Transport{DialTLSContext: func(ctx context.Context, network, addr string) (net.Conn, error) {
				state := tc.primary
				if addr == "1.0.0.1:443" {
					state = tc.backup
				}
				requests <- addr
				client, server := net.Pipe()
				go func() {
					defer server.Close()
					req, err := http.ReadRequest(bufio.NewReader(server))
					if err != nil || req.URL.Path != "/cdn-cgi/trace" {
						return
					}
					req.Body.Close()
					time.Sleep(3 * time.Millisecond)
					body := "ip=203.0.113.1\ncolo=FRA\nloc=DE\nwarp=" + state + "\n"
					fmt.Fprintf(server, "HTTP/1.1 200 OK\r\nConnection: close\r\nContent-Length: %d\r\n\r\n%s", len(body), body)
				}()
				return client, nil
			}}
			defer transport.CloseIdleConnections()
			got := measureRoute(t.Context(), infoClient(transport))
			if (got.ms > 0) != tc.want {
				t.Fatalf("unexpected route RTT %+v", got)
			}
			if len(requests) == 0 || <-requests != "1.1.1.1:443" {
				t.Fatal("wrong route target")
			}
			if tc.retry && (len(requests) == 0 || <-requests != "1.0.0.1:443") {
				t.Fatal("missing reserve probe")
			}
			if len(requests) != 0 {
				t.Fatal("unexpected fallback")
			}
		})
	}
}
func TestRouteLatencyRequiresBoundDialer(t *testing.T) {
	if routeSamples(t.Context(), nil) != nil {
		t.Fatal("allowed host fallback")
	}
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	calls := make(chan string, 4)
	replies := routeSamples(ctx, func(ctx context.Context, network, addr string) (net.Conn, error) {
		calls <- addr
		return nil, errors.New("route down")
	})
	select {
	case response := <-replies:
		if response.ms != 0 || len(calls) != 2 {
			t.Fatal("incorrect route handling", response, len(calls))
		}
	case <-time.After(3 * time.Second):
		t.Fatal("probe did not finish")
	}
}
