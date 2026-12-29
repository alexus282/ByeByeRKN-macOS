package netsetup

import (
	"errors"
	"net/netip"
	"strings"
	"testing"
)

func TestPrepareNeverChangesUntrustedRoute(t *testing.T) {
	for _, tail := range []string{"127.0.0.1 1280", "1.1.1.1 1280", "example.org 1280", "162.159.192.7 1400", "162.159.192.7 1200 en0", "::ffff:162.159.192.7 1280", "2606:4700:d0::a29f:c001%en0 1280", "-gateway 1200"} {
		if _, _, err := Prepare("utun4", "172.16.0.2 fd42::1 QUAD9 "+tail, func(string, ...string) (string, error) { t.Fatal("attempted to configure", tail); return "", nil }); err == nil {
			t.Fatal(tail)
		}
	}
}

func TestPreparePinsBeforeRoutingAndCleansOnlyOwnedRoutes(t *testing.T) {
	for _, v6 := range []bool{true, false} {
		for _, state := range []string{"ok", "existing", "collision", "loop", "configure failed", "direct"} {
			peer, gw, want := "162.159.192.7", "192.168.1.1", "192.168.1.1"
			if v6 {
				peer, gw, want = "2606:4700:d1::a29f:c31e", "fe80::1", "fe80::1%en0"
			}
			if state == "direct" {
				gw = "link#4"
			}
			adds, drops, halves, lookups, small := 0, 0, 0, 0, 0
			run := func(path string, args ...string) (string, error) {
				cmd := strings.Join(args, " ")
				if path == "/sbin/ifconfig" {
					if state == "configure failed" {
						return "", errors.New("failed interface")
					}
					return "", nil
				}
				if path != "/sbin/route" {
					t.Fatal(path)
				}
				if strings.Contains(cmd, "-host") {
					if !strings.Contains(cmd, "-ifscope en0") || !strings.Contains(cmd, "-gateway "+want) || !strings.Contains(cmd, peer) {
						t.Fatal(cmd)
					}
					if args[1] == "delete" {
						drops++
					} else if args[1] == "add" {
						if halves > 0 {
							t.Fatal("late endpoint pin")
						}
						adds++
						if state == "existing" {
							return "", errors.New("already installed")
						}
					} else {
						t.Fatal(cmd)
					}
					return "", nil
				}
				if args[1] == "add" {
					halves++
					if strings.Contains(cmd, "-mtu 1200") {
						small++
						if strings.Contains(cmd, "-inet6") {
							t.Fatal("small IPv6 MTU")
						}
					}
					return "", nil
				}
				if strings.Contains(cmd, peer) {
					lookups++
					if lookups == 2 && !strings.Contains(cmd, "-ifscope en0") {
						t.Fatal(cmd)
					}
					if lookups == 2 && state == "loop" {
						return "interface: utun4", nil
					}
					return "gateway: " + gw + "\ninterface: en0", nil
				}
				if state == "collision" {
					return "interface: utun8", nil
				}
				return "interface: utun4", nil
			}
			dns, cleanup, err := Prepare("utun4", "172.16.0.2 fd42::1 QUAD9 "+peer+" 1200", run)
			failed := state == "collision" || state == "loop" || state == "configure failed"
			if (err != nil) != failed {
				t.Fatalf("%s %s %v", peer, state, err)
			}
			if !failed {
				if drops != 0 || dns != "QUAD9" || small != 2 || lookups != 2 || halves != 4 {
					t.Fatal(peer, state, drops, dns, small, lookups, halves)
				}
				if err := cleanup(); err != nil {
					t.Fatal(err)
				}
			}
			if state == "existing" || state == "direct" {
				if drops != 0 {
					t.Fatal("deleted route we did not own")
				}
			} else if adds != 1 || drops != 1 {
				t.Fatal("missing rollback", state, adds, drops)
			}
		}
	}
}

func TestGatewayRejectsDifferentInterfaceAndOptions(t *testing.T) {
	for _, s := range []string{"1.2.3.4", "-gateway xx", "::1", "fe80::2%utun4", "ff00::1"} {
		if gateway("gateway: "+s, "en0", netip.MustParseAddr("2606:4700:d0::a29f:c001")) != "" {
			t.Fatal(s)
		}
	}
}
