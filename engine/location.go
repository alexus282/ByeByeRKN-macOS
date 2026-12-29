package engine

import (
	"context"
	"encoding/json"
	"math"
	"net"
	"net/netip"
	"time"

	"github.com/alexus282/ByeByeRKN-macOS/internal/protocol"
)

// No request ever submits an IP address as a parameter. Each Cloudflare
// request can see only the public address of the connection that made it.
type location struct {
	country string
	point   *[2]float64
}

func parseLocation(body []byte, expectedIP string) location {
	var meta struct {
		Country, ClientIP   string
		Longitude, Latitude json.Number
	}
	if json.Unmarshal(body, &meta) != nil || !upperCode(meta.Country, 2) {
		return location{}
	}
	ip, err := netip.ParseAddr(meta.ClientIP)
	if err != nil || ip.Zone() != "" || (expectedIP != "" && ip.String() != expectedIP) {
		return location{}
	}
	result := location{country: meta.Country}
	lon, a := meta.Longitude.Float64()
	lat, b := meta.Latitude.Float64()
	if a == nil && b == nil && math.Abs(lon) <= 180 && math.Abs(lat) <= 90 && (lon != 0 || lat != 0) {
		result.point = &[2]float64{math.Round(lon*10) / 10, math.Round(lat*10) / 10}
	}
	return result
}

func approximate(ctx context.Context, dial dialFunc, expected string) location {
	ctx, cancel := context.WithTimeout(ctx, 2200*time.Millisecond)
	defer cancel()
	// The trace uses an IPv4 literal. Use the same address family here.
	body, err := requestInfo(ctx, "https://speed.cloudflare.com/meta", func(ctx context.Context, _ string, addr string) (net.Conn, error) {
		return dial(ctx, "tcp4", addr)
	})
	if err != nil {
		return location{}
	}
	return parseLocation(body, expected)
}

func originalLocation(ctx context.Context, mode string) location {
	if mode == "off" {
		return location{}
	}
	ctx, cancel := context.WithTimeout(ctx, 3300*time.Millisecond)
	defer cancel()
	dial := (&net.Dialer{}).DialContext
	if mode == "" {
		if loc := approximate(ctx, dial, ""); loc.country != "" {
			return loc
		}
	}
	if trace, err := FetchTrace(ctx, dial); err == nil {
		return location{country: trace.Country}
	}
	return location{}
}

// A Psiphon verification hits Cloudflare AFTER Psiphon. Its colo is not
// the WARP data center. Retain the result from the isolated upstream test.
func (ev *routeInfo) apply(e *protocol.Event, exit Exit) {
	if e.IP != exit.IP || e.Country != exit.Country {
		e.ExitPoint = nil
	}
	e.Country, e.IP = exit.Country, exit.IP
	e.OriginCountry, e.OriginPoint = ev.origin.country, ev.origin.point
	warp := ev.upstream
	if warp.Colo == "" {
		warp = exit
	}
	e.UpstreamCountry, e.WarpColo = warp.Country, warp.Colo
}

type routeInfo struct {
	origin   location
	upstream Exit
}

func upperCode(s string, n int) bool {
	if len(s) != n {
		return false
	}
	for _, ch := range s {
		if ch < 'A' || ch > 'Z' {
			return false
		}
	}
	return true
}
