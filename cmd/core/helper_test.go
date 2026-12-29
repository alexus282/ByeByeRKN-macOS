package main

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestHelperAvailability(t *testing.T) {
	for _, readyAt := range []int{1, 2, 3, 4} {
		calls := 0
		err := connectHelper(t.Context(), func(context.Context) bool {
			calls++
			return calls == readyAt
		}, 0)
		if (err == nil) != (readyAt <= 3) || calls != min(readyAt, 3) {
			t.Errorf("available on attempt %d: calls=%d err=%v", readyAt, calls, err)
		}
	}
}

func TestStopWhileWaitingForHelper(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	calls := 0
	err := connectHelper(ctx, func(context.Context) bool {
		calls++
		cancel()
		return false
	}, time.Minute)
	if calls != 1 || !errors.Is(err, context.Canceled) {
		t.Fatalf("calls=%d err=%v", calls, err)
	}
}
