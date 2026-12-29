package protocol

import "testing"

func TestNetworkSettings(t *testing.T) {
	for _, value := range []NetworkSettings{{}, {Position: "country", Mask: "QUIC", DNS: "QUAD9", CheckInterval: 15}, {CheckInterval: 60, DNS: "ADGUARD", NoReconnect: true, Position: "off", FreshServer: true}} {
		if !value.Valid() {
			t.Errorf("valid settings rejected: %+v", value)
		}
	}
	for _, value := range []NetworkSettings{{DNS: "1.2.3.4"}, {Mask: "unsupported"}, {CheckInterval: -1}, {CheckInterval: 1}, {Position: "gps"}} {
		if value.Valid() {
			t.Errorf("invalid settings accepted: %+v", value)
		}
	}
}
