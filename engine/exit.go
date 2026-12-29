package engine

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/netip"
	"strings"
	"time"
)

// Exit is where traffic leaves Cloudflare, parsed from a cdn-cgi/trace response. The colo is an
// approximation of the path, shown to the user but never used to judge the route.
type Exit struct {
	Colo    string
	Country string
	IP      string
	Warp    bool
}

func ParseTrace(body string) (Exit, bool) {
	var exit Exit
	seen, known := false, false
	for _, line := range strings.Split(body, "\n") {
		key, value, ok := strings.Cut(strings.TrimSpace(line), "=")
		if !ok {
			continue
		}
		switch key {
		case "colo":
			exit.Colo, seen = value, true
		case "loc":
			exit.Country = value
		case "ip":
			if ip, err := netip.ParseAddr(value); err == nil && ip.Zone() == "" {
				exit.IP = ip.String()
			}
		case "warp":
			known = value == "on" || value == "plus" || value == "off"
			exit.Warp = value == "on" || value == "plus"
		}
	}
	return exit, seen && known && upperCode(exit.Colo, 3) && upperCode(exit.Country, 2)
}

const traceURL = "https://1.1.1.1/cdn-cgi/trace"

type dialFunc func(context.Context, string, string) (net.Conn, error)

// FetchTrace asks Cloudflare where our traffic leaves. The address is a literal, so the request
// cannot stall on DNS behind a half-dead tunnel; a fresh transport per call avoids reusing a
// connection that belonged to the previous route.
func FetchTrace(ctx context.Context, dial dialFunc) (Exit, error) {
	ctx, cancel := context.WithTimeout(ctx, 6*time.Second)
	defer cancel()
	return readTrace(ctx, traceURL, dial)
}

const reserveURL = "https://1.0.0.1/cdn-cgi/trace"

// Never retry a definitive warp=off as if it were a timeout. The secondary
// Cloudflare address is only for missing/invalid replies, on the same dialer.
func tunnelTrace(ctx context.Context, dial dialFunc) (Exit, error) {
	if dial == nil {
		return Exit{}, errors.New("нет интерфейса для проверки VPN")
	}
	return tryTrace(ctx, func(c context.Context, url string) (Exit, error) { return readTrace(c, url, dial) })
}
func tryTrace(ctx context.Context, check func(context.Context, string) (Exit, error)) (Exit, error) {
	var exit Exit
	var err error
	for _, url := range []string{traceURL, reserveURL} {
		if ctx.Err() != nil {
			return Exit{}, ctx.Err()
		}
		attempt, cancel := context.WithTimeout(ctx, 4*time.Second)
		exit, err = check(attempt, url)
		cancel()
		if ctx.Err() != nil {
			return Exit{}, ctx.Err()
		}
		if err == nil {
			return exit, nil
		}
	}
	return Exit{}, err
}

func readTrace(ctx context.Context, url string, dial dialFunc) (Exit, error) {
	body, err := requestInfo(ctx, url, dial)
	if err != nil {
		return Exit{}, err
	}
	exit, ok := ParseTrace(string(body))
	if !ok {
		return Exit{}, errors.New("неполный ответ Cloudflare")
	}
	return exit, nil
}

func requestInfo(ctx context.Context, url string, dial dialFunc) ([]byte, error) {
	return fetchInfo(ctx, url, infoClient(&http.Transport{DisableKeepAlives: true, DialContext: dial}))
}

func infoClient(transport *http.Transport) *http.Client {
	return &http.Client{Transport: transport, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
}

func fetchInfo(ctx context.Context, url string, client *http.Client) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	response, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer response.Body.Close()
	body, err := io.ReadAll(io.LimitReader(response.Body, 64*1024))
	if err != nil {
		return nil, err
	}
	if response.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("trace: HTTP %d", response.StatusCode)
	}
	return body, nil
}
