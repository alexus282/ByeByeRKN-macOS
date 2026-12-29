package main

import (
	"path/filepath"
	"testing"

	"github.com/alexus282/ByeByeRKN-macOS/internal/protocol"
	"github.com/alexus282/ByeByeRKN-macOS/store"
)

func TestServerResetDuringConnection(t *testing.T) {
	pipe := new(fakePipe)
	c := controller{storePath: filepath.Join(t.TempDir(), "settings.json"), session: session{input: pipe}, last: protocol.Event{State: "connected"}}
	if !c.apply(command{Action: "resetServer"}) || pipe.closed != 0 || !c.displayEvent().ResetPending {
		t.Fatal("reset aborted current session")
	}
	c.receive(protocol.Event{State: "connected", Seconds: 8})
	if !c.displayEvent().ResetPending {
		t.Fatal("tick lost pending reset")
	}
	if !c.apply(command{Action: "reconnect"}) || !c.stopping || pipe.closed != 1 || !c.reconnect {
		t.Fatal("explicit restart failed")
	}
	if c.receive(protocol.Event{State: "connected"}) {
		t.Fatal("accepted late connection")
	}
	c.receive(protocol.Event{State: "error", Text: "cleanup failed"})
	if c.reconnect || c.last.State != "error" {
		t.Fatal("attempt to reconnect after failed cleanup")
	}
	s, err := store.Open(c.storePath)
	if err != nil {
		t.Fatal(err)
	}
	if err = s.ApplyServerReset(); err != nil || c.displayEvent().ResetPending {
		t.Fatal("acknowledgement not reflected in window")
	}
}
func TestResetErrorReported(t *testing.T) {
	var c controller
	if !c.apply(command{Action: "resetServer"}) || !c.displayEvent().ResetFailed || c.displayEvent().ResetPending {
		t.Fatal("missing error")
	}
}
