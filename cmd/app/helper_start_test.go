package main

import (
	"encoding/json"
	"testing"

	"github.com/alexus282/ByeByeRKN-macOS/internal/protocol"
)

func TestHelperFirstLaunch(t *testing.T) {
	for _, tc := range []struct {
		state, tried string
		install      bool
	}{
		{"available", "", true},
		{"available", "10", false}, // canceled
		{"available", "9", false},  // preserve an earlier decision
		{"available", "removed", false},
		{"enabled", "", false},
		{"enabled", "10", false},
		{"outdated", "9", true},
		{"outdated", "", true},
		{"outdated", "10", false},
		{"outdated", "removed", false},
		{"unavailable", "", false}, // disabled in macOS
		{"approval", "", false},
		{"otherUser", "", false},
		{"missing", "", false},
		{"move", "", false}, // DMG shouldn't consume the first launch
	} {
		if got := shouldInstallHelper(tc.state, tc.tried, "10"); got != tc.install {
			t.Errorf("state=%q previous=%q install=%t", tc.state, tc.tried, got)
		}
	}
}

func TestAutoConnectWaitsForSetup(t *testing.T) {
	a := launchConnection{pending: true}
	if a.ready("busy", false) || a.ready("approval", false) || !a.ready("enabled", false) || a.ready("enabled", false) {
		t.Fatal("expected one connect after approval")
	}
	for _, state := range []string{"enabled", "available", "outdated", "unavailable", "approval", "move"} {
		a.pending = true
		if a.ready(state, true) || a.ready("enabled", false) {
			t.Errorf("pending request survived failure: %s", state)
		}
	}
	a.pending = true
	if a.ready("available", false) || a.ready("enabled", false) {
		t.Fatal("declined setup triggered a connection")
	}
	a.pending = true
	if !a.ready("enabled", false) {
		t.Fatal("relaunch with the helper installed didn't auto-connect")
	}
}

func TestTemporaryAuthorizationIsNativeOnly(t *testing.T) {
	for _, state := range []string{"enabled", "approval", "otherUser", "unavailable", "outdated", "missing", "busy", "legacy", "move", "available"} {
		var m command
		if err := json.Unmarshal([]byte(`{"Action":"connect","Provider":"warp","Region":"DE","AllowTemporary":true,"Settings":{"AllowTemporary":true}}`), &m); err != nil {
			t.Fatal(err)
		}
		pipe := new(fakePipe)
		c := controller{session: session{pipe: pipe, allowTemporary: allowTemporary(state)}}
		if !c.apply(m) {
			t.Fatal("connect failed")
		}
		var req protocol.SessionRequest
		if err := json.Unmarshal([]byte(pipe.String()), &req); err != nil {
			t.Fatal(err)
		}
		if req.AllowTemporary != (state == "available" || state == "move") {
			t.Errorf("%s unexpected temporary permission: %+v", state, req)
		}
	}
}
