package engine

import (
	"context"
	"slices"
	"testing"
)

func TestTunnelTraceFallback(t *testing.T) {
	for _, tc := range []struct {
		firstErr, firstWarp, secondWarp, wantWarp bool
		calls                                     int
	}{
		{true, false, true, true, 2}, {true, false, false, false, 2}, {false, false, true, false, 1}, {false, true, true, true, 1},
	} {
		calls := 0
		e, err := tryTrace(t.Context(), func(ctx context.Context, url string) (Exit, error) {
			calls++
			if _, ok := ctx.Deadline(); !ok {
				t.Fatal("unbounded trace")
			}
			if calls == 1 {
				if url != traceURL {
					t.Fatal(url)
				}
				if tc.firstErr {
					return Exit{}, context.DeadlineExceeded
				}
				return Exit{Warp: tc.firstWarp}, nil
			}
			if url != reserveURL {
				t.Fatal(url)
			}
			return Exit{Warp: tc.secondWarp}, nil
		})
		if err != nil || calls != tc.calls || e.Warp != tc.wantWarp {
			t.Fatal(tc, calls, e, err)
		}
	}
	ctx, cancel := context.WithCancel(t.Context())
	n := 0
	_, err := tryTrace(ctx, func(context.Context, string) (Exit, error) { n++; cancel(); return Exit{}, context.Canceled })
	if n != 1 || err != context.Canceled {
		t.Fatal("retried after stop")
	}
	if _, err := tunnelTrace(t.Context(), nil); err == nil {
		t.Fatal("allowed unscoped request")
	}
}
func TestMTUChoices(t *testing.T) {
	for mtu, want := range map[int][]int{0: {1280, 1200, 1100}, 500: {1280, 1200, 1100}, 1200: {1200, 1280, 1100}, 1100: {1100, 1200, 1280}} {
		if !slices.Equal(mtuOrder(mtu), want) {
			t.Fatal(mtu)
		}
	}
}
