package engine

import (
	"testing"
	"time"
)

func TestByteRate(t *testing.T) {
	for _, tt := range []struct {
		delta int64
		dt    time.Duration
		want  int64
	}{
		{2048, time.Second, 2048},
		{2048, 500 * time.Millisecond, 4096},
		{3072, 1500 * time.Millisecond, 2048},
		{-100, time.Second, 0},
		{100, 0, 0},
		{100, 5 * time.Millisecond, 0},
		{4096, 30 * time.Second, 0},
		{999999, time.Since(time.Time{}), 0},
	} {
		if got := byteRate(tt.delta, tt.dt); got != tt.want {
			t.Errorf("byteRate(%d,%s) = %d, want %d", tt.delta, tt.dt, got, tt.want)
		}
	}
}
