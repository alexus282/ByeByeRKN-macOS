package protocol

// DNSServerLists are the same resolver presets as on Android, in display order.
var DNSServerLists = map[string][]string{
	"CLOUDFLARE": {"1.1.1.1", "1.0.0.1", "2606:4700:4700::1111", "2606:4700:4700::1001"},
	"GOOGLE":     {"8.8.8.8", "8.8.4.4", "2001:4860:4860::8888", "2001:4860:4860::8844"},
	"ADGUARD":    {"94.140.14.14", "94.140.15.15", "2a10:50c0::ad1:ff", "2a10:50c0::ad2:ff"},
	"QUAD9":      {"9.9.9.9", "149.112.112.112", "2620:fe::fe", "2620:fe::9"},
}
