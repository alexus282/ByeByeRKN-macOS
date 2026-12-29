package netsetup

import "testing"

func TestSessionRequest(t *testing.T) {
	for _, key := range []string{"CLOUDFLARE", "GOOGLE", "ADGUARD", "QUAD9"} {
		request, preset, err := SessionRequest("192.0.2.2 fd42::2 " + key)
		if err != nil || request != "192.0.2.2 fd42::2" || preset != key {
			t.Fatalf("bad request %q %q %v", request, preset, err)
		}
	}
	for _, s := range []string{"", "10.0.0.2 fd42::1", "10.0.0.2 fd42::1 8.8.8.8", "10.0.0.2 fd42::1 GOOGLE extra", "10.0.0.2 xx GOOGLE"} {
		if _, _, err := SessionRequest(s); err == nil {
			t.Errorf("bad request accepted %q", s)
		}
	}
}
