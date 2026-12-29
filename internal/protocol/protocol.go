// Package protocol defines the messages between the macOS window and the session process.
package protocol

import "slices"

var Regions = []string{"AUTO", "AT", "CA", "CH", "DE", "FI", "FR", "GB", "JP", "NL", "SE", "SG", "US"}

func ValidRegion(region string) bool { return slices.Contains(Regions, region) }

type Options struct {
	Provider string
	Region   string
}

func (o Options) Valid() bool {
	return (o.Provider == "warp" || o.Provider == "psiphon") && ValidRegion(o.Region)
}

// NetworkSettings is snapshotted for one core invocation. It never contains
// credentials or arbitrary commands, interface names, addresses or paths.
type NetworkSettings struct {
	DNS, Mask, Position                     string
	CheckInterval                           int
	NoReconnect, FreshServer, TelegramProxy bool
}

func (s NetworkSettings) Valid() bool {
	return (s.DNS == "" || len(DNSServerLists[s.DNS]) > 0) &&
		slices.Contains([]string{"", "QUIC", "STUN", "LIGHT", "DNS", "SIP", "HEAVY", "NONE"}, s.Mask) &&
		slices.Contains([]string{"", "country", "off"}, s.Position) &&
		slices.Contains([]int{0, 15, 30, 60}, s.CheckInterval)
}

// Coordinates are approximate longitude/latitude pairs rounded to a tenth of a degree.
// A nil point means the map can only use a country label.
type Event struct {
	ResetPending, ResetFailed                                     bool
	TelegramStatus                                                string
	OriginCountry, IP, WarpColo, DNS                              string
	OriginPoint, ExitPoint                                        *[2]float64
	State, Text, Endpoint, Mask, Country, Region, UpstreamCountry string
	RTT, PsiphonRTT, RouteRTT, Rx, Tx, Seconds, RateDown, RateUp  int64
}
