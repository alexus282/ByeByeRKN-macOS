// SPDX-License-Identifier: GPL-3.0-or-later
// Compiled into the pinned Psiphon ConsoleClient by build.py.
package psiphon

import (
	"context"
	"time"
)

const sampleBytes = 64 * 1024

type quality struct {
	rtt      time.Duration
	transfer time.Duration // elapsed time to receive a fixed sample, including setup
}

func (q quality) beats(current quality) bool {
	if q.rtt <= 0 {
		return false
	}
	if current.rtt <= 0 {
		return true
	}
	if (q.transfer > 0) != (current.transfer > 0) {
		return q.transfer > 0
	}
	return q.rtt+q.transfer < current.rtt+current.transfer
}

// Invite a German candidate to the first group when available. Keep the
// remaining regions in contention and avoid filling the group with duplicates.
func diversify[T any](items []T, region func(T) string) {
	for i, item := range items {
		if region(item) == "DE" {
			items[0], items[i] = items[i], items[0]
			break
		}
	}
	distinct := map[string]bool{}
	next := 0
	for i, item := range items {
		key := region(item)
		if distinct[key] {
			continue
		}
		distinct[key] = true
		items[next], items[i] = items[i], items[next]
		next++
	}
}

// Compare only tunnels that the native connection workers already established.
// Give later candidates the same chance by comparing equal-sized transfers plus RTT.
// The original first connection remains usable if probes are unsupported.
func chooseRelay[T comparable](ctx context.Context, first T, candidates <-chan T,
	probe func(T) quality, discard func(T), budget time.Duration) (T, time.Duration) {
	const limit = 3
	type result struct {
		item T
		quality
	}
	answers := make(chan result, limit)
	entries := make([]T, 0, limit)
	start := func(item T) {
		entries = append(entries, item)
		go func() { answers <- result{item, probe(item)} }()
	}
	timer := time.NewTimer(budget)
	defer timer.Stop()
	start(first)
	best := result{first, quality{}}
	completed := 0
	var collectUntil <-chan time.Time
	var collect *time.Timer
search:
	for {
		if completed == len(entries) && candidates == nil {
			break
		}
		select {
		case <-ctx.Done():
			break search
		case <-timer.C:
			break search
		case <-collectUntil:
			break search
		case t, ok := <-candidates:
			if !ok {
				candidates = nil
				continue
			}
			start(t)
			if len(entries) == limit {
				candidates = nil
			}
		case r := <-answers:
			completed++
			if r.quality.beats(best.quality) {
				best = r
				if collect == nil && r.transfer > 0 {
					// After a response, allow a short window for other workers.
					collect = time.NewTimer(450 * time.Millisecond)
					collectUntil = collect.C
				}
			}
		}
	}
	if collect != nil {
		collect.Stop()
	}
	for _, entry := range entries {
		if entry != best.item {
			discard(entry)
		}
	}
	return best.item, best.rtt
}
