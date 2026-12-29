package psiphon

import (
	"testing"
	"time"
)

func TestFastestConnected(t *testing.T) {
	more := make(chan string, 3)
	more <- "near"
	more <- "other"
	more <- "unused"
	discarded := map[string]bool{}
	winner, latency := chooseRelay(t.Context(), "first", more, func(s string) quality {
		return map[string]quality{"first": {25 * time.Millisecond, 600 * time.Millisecond}, "near": {41 * time.Millisecond, 95 * time.Millisecond}, "other": {10 * time.Millisecond, 0}}[s]
	}, func(s string) { discarded[s] = true }, time.Second)
	if winner != "near" || latency != 41*time.Millisecond || !discarded["first"] || !discarded["other"] || len(discarded) != 2 || len(more) != 1 {
		t.Fatal(winner, latency, discarded)
	}
}
func TestFallbackAndTimeout(t *testing.T) {
	more := make(chan int, 1)
	more <- 2
	close(more)
	var drop int
	winner, rtt := chooseRelay(t.Context(), 1, more, func(int) quality { return quality{} }, func(i int) { drop = i }, time.Second)
	if winner != 1 || drop != 2 || rtt != 0 {
		t.Fatal(winner, drop, rtt)
	}
	block := make(chan struct{})
	defer close(block)
	winner, rtt = chooseRelay(t.Context(), 1, nil, func(int) quality { <-block; return quality{time.Second, 0} }, func(int) { t.Fatal("discarded only candidate") }, 5*time.Millisecond)
	if winner != 1 || rtt != 0 {
		t.Fatal(winner, rtt)
	}
}

func TestDiversify(t *testing.T) {
	group := []string{"GB", "GB", "NL", "GB", "DE", "FI", "DE"}
	diversify(group, func(s string) string { return s })
	if group[0] != "DE" {
		t.Fatal(group)
	}
	got := map[string]int{}
	for i, c := range group {
		if i < 4 && got[c] != 0 {
			t.Fatal(group)
		}
		got[c]++
	}
	if got["GB"] != 3 || got["DE"] != 2 {
		t.Fatal(group)
	}
}
