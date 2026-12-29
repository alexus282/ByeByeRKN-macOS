package main

import (
	"encoding/json"
	"github.com/alexus282/ByeByeRKN-macOS/internal/protocol"
	"strings"
	"testing"
)

func TestReconnectReusesProcess(t *testing.T) {
	pipe := new(fakePipe)
	c := controller{options: protocol.Options{Provider: "warp", Region: "DE"}, session: session{pipe: pipe}}
	if !c.apply(command{Action: "connect", Options: c.options}) {
		t.Fatal("start failed")
	}
	c.receive(protocol.Event{State: "connected"})
	c.prefs.DNS = "QUAD9"
	if !c.apply(command{Action: "reconnect"}) {
		t.Fatal("restart failed")
	}
	c.receive(protocol.Event{State: "idle"})
	if pipe.closed != 0 || c.input == nil || c.pipe != pipe || c.last.State != "working" {
		t.Fatal("replaced the session pipe")
	}
	dec := json.NewDecoder(strings.NewReader(pipe.String()))
	for i := range 3 {
		var req protocol.SessionRequest
		if dec.Decode(&req) != nil || !req.Valid() || req.Stop != (i == 1) || (i == 2 && req.Settings.DNS != "QUAD9") {
			t.Fatal("bad message", i, req)
		}
	}
}
