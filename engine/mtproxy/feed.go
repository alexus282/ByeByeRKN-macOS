package mtproxy

import (
	"context"
	"io"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

// Same source and plain MTProxy format as the Android TelegramProxies adapter.
// URLs from the list are parsed as data. They are never opened.
const feedURL = "https://raw.githubusercontent.com/SoliSpirit/mtproto/master/verified.txt"
const maxFeed = 1 << 20
const maxProxies = 256

var excluded = []netip.Prefix{
	netip.MustParsePrefix("192.0.0.0/24"), netip.MustParsePrefix("192.0.2.0/24"),
	netip.MustParsePrefix("198.18.0.0/15"), netip.MustParsePrefix("198.51.100.0/24"),
	netip.MustParsePrefix("203.0.113.0/24"), netip.MustParsePrefix("192.88.99.0/24"),
}

func parseLink(line string) (Proxy, bool) {
	if len(line) > 1024 || strings.Contains(line, "#") || !(strings.HasPrefix(line, "tg://proxy?") || strings.HasPrefix(line, "https://t.me/proxy?")) {
		return Proxy{}, false
	}
	_, query, _ := strings.Cut(line, "?")
	q, err := url.ParseQuery(query)
	if err != nil || len(q) != 3 || len(q["server"]) != 1 || len(q["port"]) != 1 || len(q["secret"]) != 1 {
		return Proxy{}, false
	}
	ip, err := netip.ParseAddr(q.Get("server"))
	if err != nil || !ip.Is4() {
		return Proxy{}, false
	}
	for _, prefix := range excluded {
		if prefix.Contains(ip) {
			return Proxy{}, false
		}
	}
	port, err := strconv.ParseUint(q.Get("port"), 10, 16)
	if err != nil || port == 0 {
		return Proxy{}, false
	}
	p := Proxy{Endpoint: netip.AddrPortFrom(ip, uint16(port)).String(), Secret: strings.ToLower(q.Get("secret"))}
	return p, p.valid()
}

func candidates(data []byte, preferred string) []Proxy {
	if len(data) > maxFeed {
		return nil
	}
	seen := make(map[string]bool)
	var result []Proxy
	for line := range strings.SplitSeq(strings.TrimPrefix(string(data), "\uFEFF"), "\n") {
		p, ok := parseLink(strings.TrimSpace(line))
		if !ok {
			continue
		}
		server, _, _ := strings.Cut(p.Endpoint, ":")
		if seen[server] {
			continue
		}
		seen[server] = true
		result = append(result, p)
		if p.Endpoint == preferred {
			result[0], result[len(result)-1] = p, result[0]
		}
		if len(result) == maxProxies {
			break
		}
	}
	return result
}

func readBounded(path string, n int64) []byte {
	f, err := os.Open(path)
	if err != nil {
		return nil
	}
	defer f.Close()
	b, err := io.ReadAll(io.LimitReader(f, n+1))
	if err != nil || int64(len(b)) > n {
		return nil
	}
	return b
}

func save(path string, data []byte) {
	f, err := os.CreateTemp(filepath.Dir(path), ".mtproxy-*")
	if err != nil {
		return
	}
	defer os.Remove(f.Name())
	_, err = f.Write(data)
	if f.Close() == nil && err == nil {
		_ = os.Rename(f.Name(), path)
	}
}

func Remember(dir, endpoint string) {
	save(filepath.Join(dir, "mtproxy-preferred"), []byte(endpoint))
}

// Download only through the confirmed WARP utun. Keep a last known list for
// outages. The preferred endpoint is only a hint, never a new candidate.
func Load(parent context.Context, dir string, dialer net.Dialer) []Proxy {
	if parent.Err() != nil || dialer.Control == nil {
		return nil
	}
	tr := &http.Transport{DialContext: dialer.DialContext, DisableKeepAlives: true, MaxResponseHeaderBytes: 32768}
	defer tr.CloseIdleConnections()
	return load(parent, dir, tr, time.Now())
}

func load(parent context.Context, dir string, tr http.RoundTripper, now time.Time) []Proxy {
	path := filepath.Join(dir, "mtproxy-list")
	preferred := string(readBounded(filepath.Join(dir, "mtproxy-preferred"), 64))
	cached := candidates(readBounded(path, maxFeed), preferred)
	if st, err := os.Stat(path); len(cached) > 0 && err == nil {
		if age := now.Sub(st.ModTime()); age >= 0 && age < 24*time.Hour {
			return cached
		}
	}
	ctx, cancel := context.WithTimeout(parent, 12*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, feedURL, nil)
	if err != nil {
		return cached
	}
	client := http.Client{Transport: tr, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	res, err := client.Do(req)
	if err != nil {
		return cached
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return cached
	}
	raw, err := io.ReadAll(io.LimitReader(res.Body, maxFeed+1))
	if err != nil || ctx.Err() != nil {
		return cached
	}
	list := candidates(raw, preferred)
	if len(list) == 0 {
		return cached
	}
	save(path, raw)
	return list
}
