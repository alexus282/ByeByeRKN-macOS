package mtproxy

import (
	"context"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func link(host string) string { return "tg://proxy?server=" + host + "&port=443&secret=" + testSecret }

func TestFeedValidation(t *testing.T) {
	for _, host := range []string{"0.0.0.0", "255.255.255.255", "100.65.1.1", "127.0.0.1", "169.254.169.254", "10.0.1.2", "172.16.0.1", "192.168.0.2", "192.0.2.1", "198.18.1.5", "149.154.167.51", "::1", "localhost", "01.1.1.1"} {
		if _, ok := parseLink(link(host)); ok {
			t.Errorf("accepted %s", host)
		}
	}
	good := link("8.8.8.8")
	for _, line := range []string{good + "#x", good + "&extra=1", good + "&server=1.1.1.1", good + "ff", strings.Replace(good, "443", "65536", 1), strings.Replace(good, "tg://proxy", "https://example.com", 1)} {
		if _, ok := parseLink(line); ok {
			t.Error("accepted invalid feed format")
		}
	}
	items := candidates([]byte("\ufeff"+good+"\r\n"+good+"\n"+strings.Replace(link("1.1.1.1"), "tg://proxy", "https://t.me/proxy", 1)), "1.1.1.1:443")
	if len(items) != 2 || items[0].Endpoint != "1.1.1.1:443" {
		t.Fatal("duplicates or preference ignored")
	}
	var data strings.Builder
	for i := 0; i < 300; i++ {
		fmt.Fprintln(&data, link(fmt.Sprintf("8.8.%d.%d", i/254, i%254+1)))
	}
	if len(candidates([]byte(data.String()), "")) != maxProxies {
		t.Fatal("missing limit")
	}
}

type fakeHTTP func(*http.Request) (*http.Response, error)

func (f fakeHTTP) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestFeedCacheAndFallback(t *testing.T) {
	dir := t.TempDir()
	n := 0
	text := link("8.8.8.8")
	tr := fakeHTTP(func(r *http.Request) (*http.Response, error) {
		n++
		if r.URL.String() != feedURL {
			t.Fatal("unexpected URL")
		}
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(text)), Request: r}, nil
	})
	now := time.Now()
	if len(load(t.Context(), dir, tr, now)) != 1 || n != 1 {
		t.Fatal("initial load")
	}
	st, err := os.Stat(filepath.Join(dir, "mtproxy-list"))
	if err != nil {
		t.Fatal(err)
	}
	if len(load(t.Context(), dir, tr, st.ModTime().Add(23*time.Hour))) != 1 || n != 1 {
		t.Fatal("cache ignored")
	}
	for _, bad := range []string{"empty", strings.Repeat("X", maxFeed+1)} {
		text = bad
		if len(load(t.Context(), dir, tr, st.ModTime().Add(25*time.Hour))) != 1 {
			t.Fatal("lost cache after bad response")
		}
	}
	if n != 3 {
		t.Fatal("missing refresh")
	}
	if Load(context.Background(), dir, net.Dialer{}) != nil {
		t.Fatal("unbound dialer allowed")
	}
}
func TestFeedDoesNotFollowRedirects(t *testing.T) {
	requests := 0
	tr := fakeHTTP(func(r *http.Request) (*http.Response, error) {
		requests++
		return &http.Response{StatusCode: 302, Header: http.Header{"Location": []string{"https://example.com/"}}, Body: io.NopCloser(strings.NewReader("")), Request: r}, nil
	})
	if load(t.Context(), t.TempDir(), tr, time.Now()) != nil || requests != 1 {
		t.Fatal("redirect followed")
	}
}
