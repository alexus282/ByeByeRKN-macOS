package engine

import (
	"context"
	"testing"
)

func TestApproximateLocation(t *testing.T) {
	ip := "198.51.100.55"
	for _, input := range []string{
		`{"clientIp":"198.51.100.55","country":"RU","latitude":"55.75130","longitude":"37.60130"}`,
		`{"clientIp":"198.51.100.55","country":"RU","latitude":55.7513,"longitude":37.6013,"colo":{"iata":"FRA"}}`,
	} {
		got := parseLocation([]byte(input), ip)
		if got.country != "RU" || got.point == nil || *got.point != [2]float64{37.6, 55.8} {
			t.Fatalf("bad coordinates: %#v", got)
		}
		if other := parseLocation([]byte(input), "203.0.113.1"); other != (location{}) {
			t.Fatal("wrong IP was accepted")
		}
	}
}

func TestLocationFallback(t *testing.T) {
	for _, input := range []string{
		`{"country":"US","clientIp":"192.0.2.1"}`,
		`{"country":"US","clientIp":"192.0.2.1","latitude":null,"longitude":"40"}`,
		`{"country":"US","clientIp":"192.0.2.1","latitude":153,"longitude":"40"}`,
		`{"country":"US","clientIp":"192.0.2.1","latitude":0,"longitude":0}`,
	} {
		got := parseLocation([]byte(input), "")
		if got.country != "US" || got.point != nil {
			t.Fatalf("expected country only, got %#v", got)
		}
	}
	if got := originalLocation(context.Background(), "off"); got != (location{}) {
		t.Fatal("lookup enabled despite opt out")
	}
	if got := parseLocation([]byte(`{"clientIp":"192.0.2.1","country":"XX1"}`), ""); got != (location{}) {
		t.Fatal("invalid code accepted")
	}
}

func TestChainedDataCenter(t *testing.T) {
	info := routeInfo{origin: location{country: "RU", point: &[2]float64{37.6, 55.8}}, upstream: Exit{Colo: "DME", Country: "RU", IP: "192.0.2.1", Warp: true}}
	e := Event{Region: "JP"}
	exit := Exit{IP: "198.51.100.1", Colo: "NRT", Country: "JP"}
	info.apply(&e, exit)
	if e.OriginCountry != "RU" || e.WarpColo != "DME" || e.IP != exit.IP || e.Country != "JP" || e.UpstreamCountry != "RU" {
		t.Fatalf("mixed hops: %+v", e)
	}
	e.ExitPoint = &[2]float64{139, 35}
	info.apply(&e, exit)
	if e.ExitPoint == nil {
		t.Fatal("lost location on periodic check")
	}
	exit.IP = "203.0.113.44"
	info.apply(&e, exit)
	if e.ExitPoint != nil || e.IP != exit.IP {
		t.Fatal("stale IP position retained")
	}
}

func TestNativeWARPTrace(t *testing.T) {
	exit, ok := ParseTrace("ip=203.0.113.72\nloc=RU\ncolo=FRA\nwarp=on\n")
	if !ok {
		t.Fatal("cannot read trace")
	}
	info := routeInfo{origin: location{country: "RU"}}
	var e Event
	info.apply(&e, exit)
	if e.OriginCountry != e.Country || e.IP != "203.0.113.72" || e.WarpColo != "FRA" {
		t.Fatalf("incorrect native WARP info: %+v", e)
	}
	exit.Colo = "HEL"
	info.apply(&e, exit)
	if e.WarpColo != "HEL" {
		t.Fatal("stale WARP data center")
	}
	if _, ok := ParseTrace("loc=RU\ncolo=<b>\nwarp=on"); ok {
		t.Fatal("invalid data center")
	}
	if data, _ := ParseTrace("loc=RU\ncolo=DME\nip=bogus\nwarp=on"); data.IP != "" {
		t.Fatal("invalid IP")
	}
}
