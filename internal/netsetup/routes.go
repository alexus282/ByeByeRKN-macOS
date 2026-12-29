// Package netsetup is the limited interface of the privileged network helper.
package netsetup

import (
	"errors"
	"fmt"
	"net/netip"
	"regexp"
	"strconv"
	"strings"

	"github.com/alexus282/ByeByeRKN-macOS/internal/protocol"
)

var utunName = regexp.MustCompile("^utun[0-9]+$")

func Addresses(request string) (string, string, error) {
	fields := strings.Fields(request)
	if len(fields) != 2 {
		return "", "", errors.New("ожидались два адреса")
	}
	a, err := netip.ParseAddr(fields[0])
	b, err6 := netip.ParseAddr(fields[1])
	if err != nil || err6 != nil || !a.Is4() || !b.Is6() || b.Is4In6() || b.Zone() != "" || !a.IsGlobalUnicast() || !b.IsGlobalUnicast() {
		return "", "", errors.New("неверные адреса VPN")
	}
	return a.String(), b.String(), nil
}

// SessionRequest accepts only a pair of tunnel addresses and a built-in resolver.
func SessionRequest(request string) (string, string, error) {
	fields := strings.Fields(request)
	if len(fields) != 3 || len(protocol.DNSServerLists[fields[2]]) < 2 {
		return "", "", errors.New("неизвестный профиль DNS")
	}
	v4, v6, err := Addresses(fields[0] + " " + fields[1])
	if err != nil {
		return "", "", err
	}
	return v4 + " " + v6, fields[2], nil
}

type runner func(command string, args ...string) (string, error)

func Interface(output string) string {
	for _, l := range strings.Split(output, "\n") {
		key, val, ok := strings.Cut(l, ":")
		if ok && strings.TrimSpace(key) == "interface" {
			return strings.TrimSpace(val)
		}
	}
	return ""
}

var halves = []struct{ family, network, check string }{
	{"-inet", "0.0.0.0/1", "1.1.1.1"}, {"-inet", "128.0.0.0/1", "208.67.222.222"},
	{"-inet6", "::/1", "2606:4700:4700::1111"}, {"-inet6", "8000::/1", "9000::1"},
}

// All routes are attached to a freshly allocated utun. Its destruction
// drops those routes, including on partial failure, without changing any
// existing default route or DNS service preferences.
func configure(name, request string, mtu int, run runner) error {
	if !utunName.MatchString(name) {
		return errors.New("неизвестное имя utun")
	}
	v4, v6, err := Addresses(request)
	if err != nil {
		return err
	}
	if _, err = run("/sbin/ifconfig", name, "inet", v4, v4, "netmask", "255.255.255.255", "mtu", "1280", "up"); err != nil {
		return err
	}
	if _, err = run("/sbin/ifconfig", name, "inet6", v6+"/128", "alias"); err != nil {
		return err
	}
	for _, r := range halves {
		args := []string{"-n", "add", r.family, r.network, "-interface", name}
		// Keep the link and IPv6 routes at the IPv6 minimum. Apply a smaller
		// working MTU only to IPv4 traffic, including both trace addresses.
		if r.family == "-inet" && mtu < 1280 {
			args = append(args, "-mtu", strconv.Itoa(mtu))
		}
		if _, err = run("/sbin/route", args...); err != nil {
			return fmt.Errorf("маршрут %s: %w", r.network, err)
		}
		out, err := run("/sbin/route", "-n", "get", r.family, r.check)
		if err != nil || Interface(out) != name {
			return fmt.Errorf("маршрут %s занят. Отключите другой VPN", r.network)
		}
	}
	return nil
}
