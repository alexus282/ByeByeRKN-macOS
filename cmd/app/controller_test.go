package main

import (
	"encoding/json"
	"os"
	"strings"
	"testing"

	"github.com/alexus282/ByeByeRKN-macOS/internal/protocol"
)

type fakePipe struct {
	strings.Builder
	closed int
}

func (p *fakePipe) Close() error { p.closed++; return nil }

func TestSelectionFromWindowAndMenu(t *testing.T) {
	var c controller
	var m command
	if err := json.Unmarshal([]byte(`{"Action":"select","Provider":"psiphon","Region":"JP","Settings":{"Motion":true}}`), &m); err != nil {
		t.Fatal(err)
	}
	if !c.apply(m) || c.options.Region != "JP" || c.last.State != "idle" || !c.menuState().canSelect {
		t.Fatal("cannot select Psiphon region")
	}
	o := c.options
	o.Provider = "warp"
	if !c.apply(command{Action: "select", Options: o}) || c.options != o {
		t.Fatal("menu switch lost the saved country")
	}
	for _, bad := range []command{
		{Action: "select", Options: protocol.Options{Provider: "warp", Region: "XX"}},
		{Action: "connect", Options: protocol.Options{Provider: "invalid", Region: "DE"}},
		{Action: "stop"}, {Action: "unsupported"},
	} {
		if c.apply(bad) || c.options != o {
			t.Errorf("accepted %+v", bad)
		}
	}
}

func TestStopWinsOverPendingEvents(t *testing.T) {
	for _, initial := range []string{"working", "connected"} {
		pipe := new(fakePipe)
		c := controller{session: session{input: pipe}, last: protocol.Event{State: initial, Text: "WARP"}}
		view := c.menuState()
		if view.canSelect || !view.canToggle || (initial == "working" && view.action != "Отменить подключение") {
			t.Fatalf("bad controls for %s: %+v", initial, view)
		}
		for _, action := range []string{"select", "connect"} {
			if c.apply(command{Action: action, Options: protocol.Options{Provider: "psiphon", Region: "DE"}}) {
				t.Fatal("second session allowed")
			}
		}
		if !c.apply(command{Action: "stop"}) || c.apply(command{Action: "stop"}) || pipe.closed != 1 {
			t.Fatal("must close pipe exactly once")
		}
		if c.receive(protocol.Event{State: "connected", Region: "US"}) || c.last.State != "stopping" || c.menuState().canToggle || c.menuState().canSelect {
			t.Fatal("late connection overwrote stop")
		}
		if !c.receive(protocol.Event{State: "idle"}) || !c.menuState().canSelect || !c.menuState().canToggle || c.input != nil {
			t.Fatal("idle controls not restored")
		}
	}
}

func TestMenuSpeedAndExit(t *testing.T) {
	c := controller{session: session{input: new(fakePipe)}}
	c.receive(protocol.Event{State: "connected", Region: "JP", Country: "CA", UpstreamCountry: "US", RateDown: 1572864})
	if m := c.menuState(); m.speed != "" || m.status != "Подключено · Япония" || m.action != "Отключить" {
		t.Fatalf("wrong Psiphon status: %+v", m)
	}
	if !c.apply(command{Action: "settings", Settings: preferences{ShowSpeed: true}}) || c.menuState().speed != " ↓ 1,5 МБ/с" {
		t.Fatal("speed setting not applied")
	}
	c.receive(protocol.Event{State: "connected", Country: "CA", RateDown: 4096})
	if m := c.menuState(); m.speed != " ↓ 4 КБ/с" || m.status != "Подключено · Канада" {
		t.Fatalf("wrong WARP status: %+v", m)
	}
	c.receive(protocol.Event{State: "error", Text: "Нет соединения"})
	if m := c.menuState(); m.speed != "" || !m.canSelect || !m.canToggle || m.action != "Повторить подключение" {
		t.Fatalf("cannot retry: %+v", m)
	}
}

func TestSelectableRegionsHaveMapLabels(t *testing.T) {
	var earth struct{ Centers map[string][]float64 }
	data, err := os.ReadFile("earth.json")
	if err != nil {
		t.Fatal(err)
	}
	if err = json.Unmarshal(data, &earth); err != nil {
		t.Fatal(err)
	}
	ui, err := os.ReadFile("app.js")
	if err != nil {
		t.Fatal(err)
	}
	for _, region := range protocol.Regions {
		if regionNames[region] == "" || !strings.Contains(string(ui), "'"+region+"'") {
			t.Errorf("missing label or control for %s", region)
		}
		if region == "AUTO" {
			continue
		}
		v := earth.Centers[region]
		if len(v) != 2 || v[0] < -180 || v[0] > 180 || v[1] < -90 || v[1] > 90 {
			t.Errorf("bad map coordinates for %s: %v", region, v)
		}
	}
}
