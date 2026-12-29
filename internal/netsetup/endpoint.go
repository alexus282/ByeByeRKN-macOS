package netsetup

import (
	"errors"
	"net/netip"
	"regexp"
	"strconv"
	"strings"

	"github.com/alexus282/ByeByeRKN-macOS/catalog"
)

var ifname = regexp.MustCompile("^[a-zA-Z][a-zA-Z0-9._-]{0,30}$")

// The privileged helper never accepts an arbitrary gateway, interface or
// destination prefix. Only an individual address from a built-in WARP
// family may get a scoped host route.
func knownPeer(addr netip.Addr) bool {
	if !addr.IsValid() || addr.Zone() != "" || addr.Is4In6() {
		return false
	}
	c := catalog.BuiltIn
	for _, s := range c.WellKnown {
		if p, err := netip.ParseAddrPort(s); err == nil && p.Addr() == addr {
			return true
		}
	}
	if addr.Is4() {
		for _, s := range c.Prefixes {
			if p, err := netip.ParsePrefix(s + "0/24"); err == nil && p.Contains(addr) {
				return true
			}
		}
	} else {
		for _, s := range c.V6Prefixes {
			if p, err := netip.ParsePrefix(s + "00/120"); err == nil && p.Contains(addr) {
				return true
			}
		}
	}
	return false
}

func parseLease(request string) (string, string, netip.Addr, int, error) {
	fields := strings.Fields(request)
	bad := errors.New("неверные параметры сетевого сеанса")
	if len(fields) != 5 {
		return "", "", netip.Addr{}, 0, bad
	}
	pair, dns, err := SessionRequest(strings.Join(fields[:3], " "))
	if err != nil {
		return "", "", netip.Addr{}, 0, err
	}
	peer, err := netip.ParseAddr(fields[3])
	mtu, e := strconv.Atoi(fields[4])
	if err != nil || !knownPeer(peer) || e != nil || (mtu != 1280 && mtu != 1200 && mtu != 1100) {
		return "", "", netip.Addr{}, 0, bad
	}
	return pair, dns, peer, mtu, nil
}

func gateway(out, iface string, peer netip.Addr) string {
	for _, line := range strings.Split(out, "\n") {
		k, v, ok := strings.Cut(line, ":")
		if !ok || strings.TrimSpace(k) != "gateway" {
			continue
		}
		addr, err := netip.ParseAddr(strings.TrimSpace(v))
		if err != nil || addr.Is4() != peer.Is4() || addr.IsMulticast() || addr.IsUnspecified() || addr.IsLoopback() || (addr.Zone() != "" && addr.Zone() != iface) {
			return ""
		}
		if addr.Is6() && addr.IsLinkLocalUnicast() {
			addr = addr.WithZone(iface)
		}
		return addr.String()
	}
	return ""
}

// Prepare one lease. The host route is scoped to the original interface.
// Never replace or delete a pre-existing route. utun owns the split defaults.
func Prepare(name, request string, run runner) (string, func() error, error) {
	pair, dns, peer, mtu, err := parseLease(request)
	if err != nil || !utunName.MatchString(name) {
		return "", nil, errors.New("неверные параметры сетевого сеанса")
	}
	family := "-inet"
	if peer.Is6() {
		family = "-inet6"
	}
	ip := peer.String()
	old, err := run("/sbin/route", "-n", "get", family, ip)
	iface := Interface(old)
	if err != nil || !ifname.MatchString(iface) || iface == name || iface == "lo0" || utunName.MatchString(iface) {
		return "", nil, errors.New("нет физического маршрута к WARP. Отключите другой VPN")
	}
	gw := gateway(old, iface, peer)
	cleanup := func() error { return nil }
	if gw != "" {
		change := func(action string) error {
			_, err := run("/sbin/route", "-n", action, family, "-host", ip, "-gateway", gw, "-ifscope", iface)
			return err
		}
		if change("add") == nil {
			cleanup = func() error {
				if change("delete") != nil {
					return errors.New("не удалось удалить временный маршрут WARP")
				}
				return nil
			}
		}
	}
	if err = configure(name, pair, mtu, run); err == nil {
		out, e := run("/sbin/route", "-n", "get", family, ip, "-ifscope", iface)
		if e != nil || Interface(out) != iface {
			err = errors.New("внешний маршрут WARP изменился при включении VPN")
		}
	}
	if err != nil {
		return "", nil, errors.Join(err, cleanup())
	}
	return dns, cleanup, nil
}
