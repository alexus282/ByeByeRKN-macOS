package engine

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http/httptest"
	"net/netip"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/alexus282/ByeByeRKN-macOS/awg"
	"github.com/alexus282/ByeByeRKN-macOS/warp"
	"github.com/amnezia-vpn/amneziawg-go/v3/tun/netstack"
)

func TestPsiphonConfig(t *testing.T) {
	for _, region := range []string{"AUTO", "DE"} {
		body, err := psiphonConfig(region, strings.Repeat("a", 64), 3219)
		if err != nil {
			t.Fatal(err)
		}
		var c map[string]any
		if err = json.Unmarshal(body, &c); err != nil {
			t.Fatal(err)
		}
		if c["PacketTunnelTunFileDescriptor"] != float64(3) || c["DisableLocalHTTPProxy"] != true || c["DisableLocalSocksProxy"] != true || c["UpstreamProxyURL"] != "http://warp:"+strings.Repeat("a", 64)+"@127.0.0.1:3219" {
			t.Fatal("wrong tunnel configuration")
		}
		if region == "AUTO" && c["EstablishTunnelServerAffinityGracePeriodMilliseconds"] != float64(0) {
			t.Fatal("old server got a head start")
		}
		if region == "AUTO" && c["EgressRegion"] != nil || region != "AUTO" && c["EgressRegion"] != region {
			t.Fatal("wrong region")
		}
		if data, err := base64.StdEncoding.DecodeString(serverListKey); err != nil || len(data) < 500 {
			t.Fatal("bad catalog key")
		}
	}
	for _, region := range []string{"", "de", "AAA", "ZZ", "DE\n"} {
		if _, err := psiphonConfig(region, strings.Repeat("a", 64), 80); err == nil {
			t.Fatal(region)
		}
	}
	if _, err := psiphonConfig("DE", "", 80); err == nil {
		t.Fatal("missing credential")
	}
	if _, err := startPsiphon(t.Context(), "", "", "DE", nil, nil); err == nil {
		t.Fatal("missing WARP must not start a client")
	}
}

func TestRegionAndInterruptedVerification(t *testing.T) {
	var l link
	event := func(line string) {
		var n notice
		if err := json.Unmarshal([]byte(line), &n); err != nil {
			t.Fatal(err)
		}
		l.observe(n)
	}
	const up = `{"noticeType":"Tunnels","data":{"count":1}}`
	const de = `{"noticeType":"ConnectedServerRegion","data":{"serverRegion":"DE"}}`
	event(up)
	if ready, _, _ := l.state("DE"); ready {
		t.Fatal("no region yet")
	}
	event(de)
	ready, _, gen := l.state("DE")
	e := Exit{Country: "DE"}
	if !ready || !l.verified("DE", gen, e) || l.verified("JP", gen, e) || l.verified("DE", gen, Exit{Country: "DE", Warp: true}) {
		t.Fatal("wrong exit accepted")
	}
	event(`{"noticeType":"Tunnels","data":{"count":0}}`)
	event(de)
	event(up)
	if l.verified("DE", gen, e) {
		t.Fatal("accepted a stale trace")
	}
	event(`{"noticeType":"Exiting"}`)
	event(up)
	if ready, _, _ := l.state("AUTO"); ready {
		t.Fatal("reused an exited client")
	}
	for _, s := range []string{"colo=JFK\nloc=US", "colo=JFK\nloc=US\nwarp=unknown", "warp=off\ncolo=JFK"} {
		if _, ok := ParseTrace(s); ok {
			t.Fatal("incomplete trace accepted")
		}
	}
}

func TestConnectAuthenticationAndNoFallback(t *testing.T) {
	calls := 0
	h := warpConnect("testing", func(_ context.Context, network, addr string) (net.Conn, error) {
		calls++
		if network != "tcp" || addr != "site.invalid:443" {
			t.Fatal(addr)
		}
		return nil, errors.New("upstream lost")
	})
	for i, code := range []int{407, 405, 502} {
		req := httptest.NewRequest("CONNECT", "site.invalid:443", nil)
		if i != 0 {
			req.Header.Set("Proxy-Authorization", "Basic "+base64.StdEncoding.EncodeToString([]byte("warp:testing")))
		}
		if i == 1 {
			req.Method = "GET"
		}
		response := httptest.NewRecorder()
		h(response, req)
		if response.Code != code {
			t.Fatalf("got %d, want %d", response.Code, code)
		}
	}
	if calls != 1 {
		t.Fatalf("dialed %d times", calls)
	}
}

// Exercise a real pair of AmneziaWG devices with only local UDP and two
// private stacks. No cloud account, root, OS routes or external network.
func TestLocalAWGTunnel(t *testing.T) {
	if os.Getenv("BYEBYERKN_NETWORK_TESTS") != "1" {
		t.Skip("set BYEBYERKN_NETWORK_TESTS=1 to enable local socket integration tests")
	}
	checkLocalAWG(t, false)
}

// Replacing the private stack with an OS-facing interface must preserve the
// existing handshake and outer UDP socket, including across a blocked Read.
func TestHandoffKeepsVerifiedSession(t *testing.T) {
	if os.Getenv("BYEBYERKN_NETWORK_TESTS") != "1" {
		t.Skip("set BYEBYERKN_NETWORK_TESTS=1 to enable local socket integration tests")
	}
	checkLocalAWG(t, true)
}

func checkLocalAWG(t *testing.T, swap bool) {
	var handoff *handoffTun
	var clientBind *scopedBind
	var handshake func() time.Time
	var addresses [2]netip.AddrPort
	var keys [2]warp.KeyPair
	var stacks [2]*netstack.Net
	var reserved [2]*net.UDPConn
	for i := range addresses {
		key, err := warp.GenerateKeyPair()
		if err != nil {
			t.Fatal(err)
		}
		keys[i] = key
		u, err := net.ListenUDP("udp4", &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1)})
		if err != nil {
			t.Fatal(err)
		}
		reserved[i] = u
		addresses[i] = u.LocalAddr().(*net.UDPAddr).AddrPort()
	}
	for i := range addresses {
		nic, stack, err := netstack.CreateNetTUN([]netip.Addr{netip.MustParseAddr(fmt.Sprintf("10.55.0.%d", i+1))}, nil, 1280)
		if err != nil {
			t.Fatal(err)
		}
		stacks[i] = stack
		uapi, err := RenderUAPI(keys[i].Private, keys[1-i].Public, addresses[1-i].String(), awg.NewParams(awg.QUIC, ""))
		if err != nil {
			t.Fatal(err)
		}
		uapi = strings.Replace(uapi, "listen_port=0", fmt.Sprintf("listen_port=%d", addresses[i].Port()), 1)
		reserved[i].Close()
		b := &scopedBind{peer: addresses[1-i]}
		if i == 0 && swap {
			handoff = newHandoff(nic)
			nic = handoff
			clientBind = b
		}
		dev, err := launchAWG(nic, b, uapi)
		if err != nil {
			t.Fatal(err)
		}
		defer dev.Close()
		if i == 0 {
			handshake = func() time.Time { return statsOf(dev).Handshake }
		}
	}
	dest := netip.MustParseAddrPort("10.55.0.2:8080")
	l, err := stacks[1].ListenTCPAddrPort(dest)
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()
	exchange := func() {
		go func() {
			c, e := l.Accept()
			if e == nil {
				defer c.Close()
				io.WriteString(c, "verified")
			}
		}()
		ctx, cancel := context.WithTimeout(t.Context(), 6*time.Second)
		defer cancel()
		c, err := stacks[0].DialContext(ctx, "tcp", dest.String())
		if err != nil {
			t.Fatal(err)
		}
		defer c.Close()
		c.SetReadDeadline(time.Now().Add(2 * time.Second))
		msg := make([]byte, 8)
		if _, err := io.ReadFull(c, msg); err != nil || string(msg) != "verified" {
			t.Fatalf("bad tunnel payload %q: %v", msg, err)
		}
	}
	exchange()
	if !swap {
		return
	}
	clientBind.mu.Lock()
	socket := clientBind.socket
	clientBind.mu.Unlock()
	first := handshake()
	if first.IsZero() || socket == nil {
		t.Fatal("no session before handoff")
	}
	host, next, err := netstack.CreateNetTUN([]netip.Addr{netip.MustParseAddr("10.55.0.1")}, nil, 1280)
	if err != nil {
		t.Fatal(err)
	}
	if err = handoff.attach(host); err != nil {
		t.Fatal(err)
	}
	stacks[0] = next
	exchange()
	if !handshake().Equal(first) {
		t.Fatal("AWG renegotiated during handoff")
	}
	clientBind.mu.Lock()
	defer clientBind.mu.Unlock()
	if clientBind.socket != socket {
		t.Fatal("socket reopened during handoff")
	}
}

// Optional integration test with the official host-architecture console
// client. Replace only the OS packet interface with proxy mode. The local
// test upstream refuses the bootstrap connection without forwarding it.
func TestPsiphonBootstrap(t *testing.T) {
	if os.Getenv("BYEBYERKN_NETWORK_TESTS") != "1" {
		t.Skip("set BYEBYERKN_NETWORK_TESTS=1 to enable local socket integration tests")
	}
	path := os.Getenv("PSIPHON_TEST_CLIENT")
	if path == "" {
		t.Skip("set PSIPHON_TEST_CLIENT for the host binary")
	}
	token := strings.Repeat("c", 64)
	reached := make(chan string, 1)
	server := httptest.NewServer(warpConnect(token, func(_ context.Context, network, target string) (net.Conn, error) {
		select {
		case reached <- target:
		default:
		}
		return nil, errors.New("local test")
	}))
	defer server.Close()
	data, err := psiphonConfig("DE", token, server.Listener.Addr().(*net.TCPAddr).Port)
	if err != nil {
		t.Fatal(err)
	}
	var config map[string]any
	json.Unmarshal(data, &config)
	delete(config, "PacketTunnelTunFileDescriptor")
	delete(config, "PacketTunnelTransparentDNSIPv4Address")
	config["DisableLocalSocksProxy"] = false
	data, err = json.Marshal(config)
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	file := filepath.Join(dir, "check.json")
	if err := os.WriteFile(file, data, 0600); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(t.Context(), 12*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, path, "-config", file, "-dataRootDirectory", dir)
	cmd.Dir = dir
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	done := make(chan error, 1)
	go func() { done <- cmd.Wait() }()
	select {
	case addr := <-reached:
		cancel()
		<-done
		if !strings.HasSuffix(addr, ":443") {
			t.Fatal(addr)
		}
	case err := <-done:
		t.Fatalf("Psiphon ended before using the upstream: %v", err)
	case <-ctx.Done():
		<-done
		t.Fatal("no authenticated bootstrap request")
	}
}
