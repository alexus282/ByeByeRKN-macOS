package main

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"io"
	"strings"
	"testing"
	"time"

	"github.com/alexus282/ByeByeRKN-macOS/internal/protocol"
)

func TestReuseCoreAndStopOnWindowExit(t *testing.T) {
	read, ui := io.Pipe()
	window, write := io.Pipe()
	defer ui.Close()
	defer window.Close()
	ctx, cancel := context.WithTimeout(t.Context(), 4*time.Second)
	defer cancel()
	defer context.AfterFunc(ctx, func() { window.Close(); ui.Close() })()
	finished := make(chan struct{})
	var starts, releases int
	go func() {
		defer close(finished)
		defer write.Close()
		serveSessions(ctx, read, write, func(c context.Context, r protocol.SessionRequest, emit func(protocol.Event)) error {
			starts++
			emit(protocol.Event{State: "connected", Text: r.Provider, Region: r.Region, DNS: r.Settings.DNS})
			<-c.Done()
			releases++
			if starts == 2 {
				return errors.New("test cleanup failure")
			}
			return c.Err()
		})
	}()
	input := json.NewEncoder(ui)
	events := json.NewDecoder(bufio.NewReader(window))
	for i, provider := range []string{"warp", "psiphon", "warp"} {
		req := protocol.SessionRequest{Options: protocol.Options{Provider: provider, Region: "DE"}}
		if i == 2 {
			req.Settings.DNS = "QUAD9"
		}
		if err := input.Encode(req); err != nil {
			t.Fatal(err)
		}
		var ev protocol.Event
		if err := events.Decode(&ev); err != nil || ev.Text != provider || ev.DNS != req.Settings.DNS {
			t.Fatal("settings or session lost", err, ev)
		}
		if i == 2 {
			break
		}
		// A duplicate start must not replace an active session.
		if err := input.Encode(req); err != nil {
			t.Fatal(err)
		}
		if err := input.Encode(protocol.SessionRequest{Stop: true}); err != nil {
			t.Fatal(err)
		}
		want := []string{"idle", "error"}[i]
		if err := events.Decode(&ev); err != nil || ev.State != want {
			t.Fatal("terminal event", err, ev)
		}
	}
	ui.Close()
	// Even if a terminal message races EOF, the core must drain and close.
	io.Copy(io.Discard, window)
	select {
	case <-finished:
	case <-ctx.Done():
		t.Fatal("core outlived parent")
	}
	if starts != 3 || releases != 3 {
		t.Fatalf("starts=%d releases=%d", starts, releases)
	}
}

func TestBadCommandDoesNotStartSession(t *testing.T) {
	for _, s := range []string{"{}", "{bad", "{\"Provider\":\"warp\",\"Region\":\"XX\"}", strings.Repeat("x", 5000)} {
		serveSessions(t.Context(), strings.NewReader(s), io.Discard, func(context.Context, protocol.SessionRequest, func(protocol.Event)) error {
			t.Error("unexpected session")
			return nil
		})
	}
}
func TestApprovalErrorsDoNotRevealPaths(t *testing.T) {
	for code, want := range map[string]string{"(-128)": "отменён", "(-60006)": "отменён", "(-60005)": "отказала", "(126)": "заблокировала", "(137)": "заблокировала", "(127)": "не найден", "": "не запустился"} {
		msg := authorizationError("/Users/private/name.app " + code).Error()
		if strings.Contains(msg, "private") || !strings.Contains(msg, want) {
			t.Fatal(msg)
		}
	}
}
