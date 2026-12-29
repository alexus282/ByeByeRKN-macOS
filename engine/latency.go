package engine

import (
	"context"
	"net/http"
	"net/http/httptrace"
	"sync"
	"time"
)

// A sample belongs to one live session. Zero means no recent reply.
type latencySample struct {
	ms int64
	at time.Time
}

func (s latencySample) current(now time.Time) int64 {
	age := now.Sub(s.at)
	if age < 0 || age > 12*time.Second {
		return 0
	}
	return s.ms
}
func latency(d time.Duration) latencySample {
	if d <= 0 || d > 5*time.Second {
		return latencySample{}
	}
	return latencySample{max(1, d.Round(time.Millisecond).Milliseconds()), time.Now()}
}

// Measure one TCP handshake to Cloudflare on the verified WARP path. The
// caller passes either the WARP-bound utun dialer or its private netstack,
// never a default dialer and never the downstream Psiphon packet tunnel.
func measureWarp(ctx context.Context, dial dialFunc) latencySample {
	if dial == nil {
		return latencySample{}
	}
	for _, addr := range []string{"1.1.1.1:443", "1.0.0.1:443"} {
		if ctx.Err() != nil {
			break
		}
		attempt, cancel := context.WithTimeout(ctx, 2*time.Second)
		started := time.Now()
		conn, err := dial(attempt, "tcp4", addr)
		elapsed := time.Since(started)
		timedOut := attempt.Err() != nil
		cancel()
		if conn != nil {
			conn.Close()
		}
		if err == nil && conn != nil && !timedOut {
			return latency(elapsed)
		}
	}
	return latencySample{}
}

// Only the interface-bound final dialer can measure the whole route.
// Reuse HTTPS within one verified session. The private upstream stack does
// not see this probe until Psiphon has put it into its own transport.
func routeSamples(ctx context.Context, verifyDial dialFunc) <-chan latencySample {
	if verifyDial == nil {
		return nil
	}
	client := infoClient(&http.Transport{
		DialContext: verifyDial, IdleConnTimeout: 11 * time.Second, MaxIdleConnsPerHost: 1,
		DisableCompression: true,
	})
	return sampleLoop(ctx, func(c context.Context) latencySample {
		return measureRoute(c, client)
	}, client.CloseIdleConnections)
}

// Time from a ready HTTPS connection to the first response byte. This
// omits TCP/TLS setup but includes the remote service's response time.
// Require a verified Cloudflare response beyond the Psiphon exit.
func measureRoute(ctx context.Context, client *http.Client) latencySample {
	for _, url := range []string{traceURL, reserveURL} {
		if ctx.Err() != nil {
			break
		}
		attempt, cancel := context.WithTimeout(ctx, 2*time.Second)
		var mu sync.Mutex
		var ready, first time.Time
		timing := &httptrace.ClientTrace{
			GotConn: func(httptrace.GotConnInfo) {
				mu.Lock()
				ready, first = time.Now(), time.Time{}
				mu.Unlock()
			},
			GotFirstResponseByte: func() {
				mu.Lock()
				first = time.Now()
				mu.Unlock()
			},
		}
		body, err := fetchInfo(httptrace.WithClientTrace(attempt, timing), url, client)
		expired := attempt.Err() != nil
		cancel()
		if err != nil || expired {
			continue
		}
		exit, ok := ParseTrace(string(body))
		if !ok {
			continue
		}
		if exit.Warp {
			return latencySample{}
		}
		mu.Lock()
		start, end := ready, first
		mu.Unlock()
		if !start.IsZero() && end.After(start) {
			return latency(end.Sub(start))
		}
	}
	return latencySample{}
}

func sampleLoop(ctx context.Context, measure func(context.Context) latencySample, cleanup func()) <-chan latencySample {
	results := make(chan latencySample, 1)
	go func() {
		if cleanup != nil {
			defer cleanup()
		}
		tick := time.NewTicker(5 * time.Second)
		defer tick.Stop()
		for ctx.Err() == nil {
			sample := measure(ctx)
			select {
			case results <- sample:
			case <-ctx.Done():
				return
			}
			select {
			case <-ctx.Done():
				return
			case <-tick.C:
			}
		}
	}()
	return results
}
