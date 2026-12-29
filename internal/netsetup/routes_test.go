package netsetup

import (
	"errors"
	"strings"
	"testing"
)

func TestInvalidRequestsNeverChangeRoutes(t *testing.T) {
	for _, request := range []string{"", "localhost ::1", "1.1.1.1 ::1", "192.0.2.2 fd42::1%en0", "-help fd42::1", "10.0.0.1 fd42::1 extra", "10.0.0.1 10.1.1.1"} {
		if err := configure("utun21", request, 1280, func(string, ...string) (string, error) { t.Fatal("unexpected command"); return "", nil }); err == nil {
			t.Fatal(request)
		}
	}
}

func TestInterfaceRoutesAndRollbackBoundary(t *testing.T) {
	for _, fail := range []int{0, 6} {
		count := 0
		err := configure("utun21", "192.0.2.2 fd42::1", 1280, func(path string, args ...string) (string, error) {
			count++
			if path != "/sbin/ifconfig" && path != "/sbin/route" {
				t.Fatal(path)
			}
			if count == fail {
				return "", errors.New("test collision")
			}
			if !strings.Contains(strings.Join(args, " "), "get") && !strings.Contains(strings.Join(args, " "), "utun21") {
				t.Fatal(args)
			}
			return "  interface: utun21\n", nil
		})
		if fail == 0 && (err != nil || count != 10) || fail > 0 && (err == nil || count != fail) {
			t.Fatalf("error %v count %d", err, count)
		}
	}
}
