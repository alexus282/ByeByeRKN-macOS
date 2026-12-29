package main

import (
	"errors"
	"github.com/alexus282/ByeByeRKN-macOS/internal/protocol"

	"github.com/ebitengine/purego"
)

// A temporary SystemConfiguration value belongs to the helper's dynamic
// store session. configd removes it even when the helper crashes.
func temporaryDNS(name, preset string) (func(), error) {
	cf, err := purego.Dlopen("/System/Library/Frameworks/CoreFoundation.framework/CoreFoundation", purego.RTLD_LAZY)
	if err != nil {
		return nil, err
	}
	keep := false
	defer func() {
		if !keep {
			purego.Dlclose(cf)
		}
	}()
	sc, err := purego.Dlopen("/System/Library/Frameworks/SystemConfiguration.framework/SystemConfiguration", purego.RTLD_LAZY)
	if err != nil {
		return nil, err
	}
	defer func() {
		if !keep {
			purego.Dlclose(sc)
		}
	}()
	var str func(uintptr, string, uint32) uintptr
	var data func(uintptr, string, int) uintptr
	var plist func(uintptr, uintptr, uintptr, uintptr, uintptr) uintptr
	var release func(uintptr)
	var create func(uintptr, uintptr, uintptr, uintptr) uintptr
	var add func(uintptr, uintptr, uintptr) bool
	purego.RegisterLibFunc(&str, cf, "CFStringCreateWithCString")
	purego.RegisterLibFunc(&data, cf, "CFDataCreate")
	purego.RegisterLibFunc(&plist, cf, "CFPropertyListCreateWithData")
	purego.RegisterLibFunc(&release, cf, "CFRelease")
	purego.RegisterLibFunc(&create, sc, "SCDynamicStoreCreate")
	purego.RegisterLibFunc(&add, sc, "SCDynamicStoreAddTemporaryValue")
	servers := protocol.DNSServerLists[preset]
	if len(servers) < 2 {
		return nil, errors.New("неизвестный DNS")
	}
	// Only the two built-in IPv4 resolvers in the preset enter the plist.
	// The Psiphon packet tunnel uses a single transparent DNS address.
	entries := "<string>" + servers[0] + "</string>"
	if preset != "CLOUDFLARE" {
		entries += "<string>" + servers[1] + "</string>"
	}
	xml := `<plist version="1.0"><dict>
 <key>ServerAddresses</key><array>` + entries + `</array>
 <key>SupplementalMatchDomains</key><array><string></string></array>
 <key>SupplementalMatchOrders</key><array><integer>1</integer></array>
 <key>SearchOrder</key><integer>1</integer>
 </dict></plist>`
	key := str(0, "State:/Network/Service/ByeByeRKN-"+name+"/DNS", 0x08000100)
	defer release(key)
	raw := data(0, xml, len(xml))
	defer release(raw)
	dict := plist(0, raw, 0, 0, 0)
	if dict == 0 {
		return nil, errors.New("не удалось подготовить DNS")
	}
	defer release(dict)
	session := create(0, key, 0, 0)
	if session == 0 {
		return nil, errors.New("не удалось открыть SystemConfiguration")
	}
	if !add(session, key, dict) {
		release(session)
		return nil, errors.New("macOS не применила DNS для VPN")
	}
	keep = true
	return func() { release(session); purego.Dlclose(sc); purego.Dlclose(cf) }, nil
}
