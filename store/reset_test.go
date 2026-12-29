package store

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/alexus282/ByeByeRKN-macOS/warp"
)

func TestOneShotServerReset(t *testing.T) {
	path := filepath.Join(t.TempDir(), "ByeByeRKN", "settings.json")
	s, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	if err = s.SetSettings(Settings{DNS: "QUAD9"}); err != nil {
		t.Fatal(err)
	}
	if err = s.SetAccount(&warp.WarpAccount{ID: "preserve"}); err != nil {
		t.Fatal(err)
	}
	old := &Candidate{Endpoint: "192.0.2.18:443"}
	if err = s.SetLastGood(old); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 2; i++ {
		if err = RequestServerReset(path); err != nil {
			t.Fatal(err)
		}
	}
	if !ServerResetPending(path) || s.LastGood() != old {
		t.Fatal("request altered active session")
	}
	// A session that is still starting can save another route after the click.
	if err = s.SetLastGood(&Candidate{Endpoint: "192.0.2.19:443"}); err != nil {
		t.Fatal(err)
	}
	s, err = Open(path)
	if err != nil {
		t.Fatal(err)
	}
	if err = s.ApplyServerReset(); err != nil {
		t.Fatal(err)
	}
	s, err = Open(path)
	if err != nil {
		t.Fatal(err)
	}
	if s.LastGood() != nil || ServerResetPending(path) || s.Account() == nil || s.Account().ID != "preserve" || s.Settings().DNS != "QUAD9" {
		t.Fatal("incorrect reset")
	}
	if err = s.SetLastGood(old); err != nil {
		t.Fatal(err)
	}
	if err = s.ApplyServerReset(); err != nil || s.LastGood() != old {
		t.Fatal("reset repeated")
	}
}

func TestResetSurvivesWriteFailure(t *testing.T) {
	path := filepath.Join(t.TempDir(), "settings.json")
	s, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	if err = RequestServerReset(path); err != nil {
		t.Fatal(err)
	}
	if err = os.Mkdir(path, 0700); err != nil {
		t.Fatal(err)
	}
	if err = s.ApplyServerReset(); err == nil || !ServerResetPending(path) {
		t.Fatal("failed reset was acknowledged")
	}
}
