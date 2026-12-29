package main

import (
	"encoding/json"
	"testing"

	"github.com/alexus282/ByeByeRKN-macOS/internal/protocol"
)

func TestPreferencesRoundTrip(t *testing.T) {
	var c controller
	var m command
	if err := json.Unmarshal([]byte(`{"Action":"settings","Settings":{"AutoConnect":true,"ShowSpeed":true,"CheckInterval":15,"DNS":"QUAD9","Position":"country","Mask":"QUIC","Motion":true,"HideIP":true,"Megabits":true}}`), &m); err != nil || !c.apply(m) {
		t.Fatal(err)
	}
	data, err := json.Marshal(c.prefs)
	var loaded preferences
	if err != nil || json.Unmarshal(data, &loaded) != nil || c.prefs != loaded || loaded.Position != "country" || !loaded.HideIP || !loaded.AutoConnect || !loaded.Motion || loaded.Mask != "QUIC" {
		t.Fatalf("lost preference: %s", data)
	}
	c.receive(protocol.Event{State: "connected", RateDown: 1250000})
	if s := c.menuState().speed; s != " ↓ 10,0 Мбит/с" {
		t.Errorf("unexpected speed: %s", s)
	}
	m.Settings.DNS = "invalid"
	if c.apply(m) || c.prefs != loaded {
		t.Error("invalid settings committed")
	}
}

func TestChangeLanguageInSession(t *testing.T) {
	var c controller
	change := func(lang string) bool {
		return c.apply(command{Action: "settings", Settings: preferences{Language: lang, ShowSpeed: true}})
	}
	if !change("fa") || c.menuState().action != "اتصال" {
		t.Fatal("missing Persian action")
	}
	event := protocol.Event{State: "connected", Region: "DE", RateDown: 1572864}
	c.receive(event)
	if view := c.menuState(); view.status != "متصل · آلمان" || view.speed != " ↓ 1.5 MB/s" {
		t.Errorf("Persian menu: %+v", view)
	}
	if !change("en") || c.menuState().status != "Connected · Germany" || c.last != event {
		t.Fatal("language change disturbed connection")
	}
	if change("unknown") || !change("") || c.prefs.Language != "en" {
		t.Fatal("invalid language overwrote preferences")
	}
	data, err := json.Marshal(c.prefs)
	var loaded preferences
	if err != nil || json.Unmarshal(data, &loaded) != nil || loaded.Language != "en" {
		t.Fatal("language lost in preferences")
	}
}
