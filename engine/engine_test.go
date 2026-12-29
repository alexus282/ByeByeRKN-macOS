package engine

import (
	"context"
	"encoding/base64"
	"strings"
	"testing"

	"github.com/alexus282/ByeByeRKN-macOS/awg"
	"github.com/alexus282/ByeByeRKN-macOS/warp"
)

func testKey(fill byte) string {
	key := make([]byte, 32)
	for i := range key {
		key[i] = fill
	}
	return base64.StdEncoding.EncodeToString(key)
}

func TestRenderUAPISplitsDeviceAndPeerSections(t *testing.T) {
	params := awg.NewParams(awg.QUIC, "ya.ru")
	text, err := RenderUAPI(testKey(1), testKey(2), "162.159.192.1:2408", params)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		"private_key=" + strings.Repeat("01", 32),
		"listen_port=0",
		"replace_peers=true",
		"h1=1",
		"i1=<b 0x",
		"public_key=" + strings.Repeat("02", 32),
		"endpoint=162.159.192.1:2408",
		"allowed_ip=0.0.0.0/0",
		"allowed_ip=::/0",
		"persistent_keepalive_interval=25",
	} {
		if !strings.Contains(text, want+"\n") && !strings.HasSuffix(want, "0x") {
			t.Fatalf("%q missing in:\n%s", want, text)
		}
	}
	// Device keys must precede the peer: after public_key the parser switches sections.
	if strings.Index(text, "jc=") > strings.Index(text, "public_key=") {
		t.Fatal("obfuscation keys ended up in the peer section")
	}
	if !strings.HasSuffix(text, "\n\n") {
		t.Fatal("the operation must end with an empty line")
	}
}

func TestRenderUAPIRejectsUnresolvedEndpoints(t *testing.T) {
	if _, err := RenderUAPI(testKey(1), testKey(2), "engage.cloudflareclient.com:2408", awg.Params{}); err == nil {
		t.Fatal("a name is not a valid UAPI endpoint")
	}
}

func TestResolveEndpoint(t *testing.T) {
	for endpoint, want := range map[string]string{
		"162.159.192.1:2408":           "162.159.192.1:2408",
		"[2606:4700:d0::a29f:c001]:80": "[2606:4700:d0::a29f:c001]:80",
	} {
		got, err := ResolveEndpoint(context.Background(), endpoint)
		if err != nil || got != want {
			t.Fatalf("%s: got %q, %v", endpoint, got, err)
		}
	}
	if _, err := ResolveEndpoint(context.Background(), "162.159.192.1"); err == nil {
		t.Fatal("an endpoint without a port must be rejected")
	}
}

func TestParseIpcGet(t *testing.T) {
	stats := ParseIpcGet("private_key=00\nlisten_port=0\nlast_handshake_time_sec=1700000000\nlast_handshake_time_nsec=500\ntx_bytes=100\nrx_bytes=200\nendpoint=162.159.192.1:2408\n")
	if stats.Rx != 200 || stats.Tx != 100 || stats.Endpoint != "162.159.192.1:2408" {
		t.Fatalf("%+v", stats)
	}
	if stats.Handshake.Unix() != 1700000000 {
		t.Fatalf("handshake: %v", stats.Handshake)
	}
	if !ParseIpcGet("rx_bytes=1\n").Handshake.IsZero() {
		t.Fatal("no handshake must stay zero")
	}
}

func TestParseTrace(t *testing.T) {
	exit, ok := ParseTrace("fl=1\nip=104.28.1.1\nts=1\ncolo=FRA\nwarp=on\nloc=RU\n")
	if !ok || !exit.Warp || exit.Colo != "FRA" || exit.Country != "RU" {
		t.Fatalf("%+v %v", exit, ok)
	}
	if _, ok := ParseTrace("warp=off\n"); ok {
		t.Fatal("a response without colo is not a trace")
	}
}

func testAccount() *warp.WarpAccount {
	return &warp.WarpAccount{
		PrivateKey: testKey(1), PeerPublicKey: testKey(2),
		AddressV4: "172.16.0.2", AddressV6: "2606:4700:110::1",
	}
}

func TestRenderConfig(t *testing.T) {
	text := RenderConfig(testAccount(), "162.159.192.1:2408", awg.NewParams(awg.None, ""), []string{"1.1.1.1"}, 1280)
	for _, want := range []string{"[Interface]", "Address = 172.16.0.2/32, 2606:4700:110::1/128", "DNS = 1.1.1.1", "MTU = 1280", "[Peer]", "AllowedIPs = 0.0.0.0/0, ::/0", "PersistentKeepalive = 25"} {
		if !strings.Contains(text, want) {
			t.Fatalf("%q missing in:\n%s", want, text)
		}
	}
}
