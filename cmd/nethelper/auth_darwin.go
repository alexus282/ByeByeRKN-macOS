package main

import (
	"encoding/base64"
	"net"
	"os"
	"syscall"

	"github.com/alexus282/ByeByeRKN-macOS/internal/netsetup"
	"github.com/alexus282/ByeByeRKN-macOS/internal/service"
	"github.com/ebitengine/purego"
	"golang.org/x/sys/unix"
)

// Set only by the packaging step, after the core has been signed.
var coreHashes string

func foregroundUID() uint32 {
	st, err := os.Stat("/dev/console")
	if err != nil {
		return 0
	}
	return st.Sys().(*syscall.Stat_t).Uid
}

func allowedClient(c *net.UnixConn, owner uint32) bool {
	uid, _, err := netsetup.Peer(c)
	if err != nil || uid == 0 || uid != foregroundUID() || (owner != 0 && uid != owner) {
		return false
	}
	raw, err := c.SyscallConn()
	if err != nil {
		return false
	}
	var option func(int32, int32, int32, *byte, *uint32) int32
	purego.RegisterLibFunc(&option, purego.RTLD_DEFAULT, "getsockopt")
	var token [32]byte
	size := uint32(len(token))
	ok := false
	err = raw.Control(func(fd uintptr) {
		ok = option(int32(fd), unix.SOL_LOCAL, unix.LOCAL_PEERTOKEN, &token[0], &size) == 0 && size == uint32(len(token))
	})
	if err != nil || !ok {
		return false
	}
	return signedCore(token, service.Requirement(coreHashes))
}

// Resolve the live process from its kernel-provided audit token. A PID
// lookup on its own would allow the process to change between checks.
func signedCore(token [32]byte, requirement string) bool {
	if requirement == "" {
		return false
	}
	cf, e := purego.Dlopen("/System/Library/Frameworks/CoreFoundation.framework/CoreFoundation", purego.RTLD_LAZY)
	if e != nil {
		return false
	}
	defer purego.Dlclose(cf)
	sec, e := purego.Dlopen("/System/Library/Frameworks/Security.framework/Security", purego.RTLD_LAZY)
	if e != nil {
		return false
	}
	defer purego.Dlclose(sec)
	var release func(uintptr)
	var data func(uintptr, string, int) uintptr
	var plist func(uintptr, uintptr, uintptr, uintptr, uintptr) uintptr
	var str func(uintptr, string, uint32) uintptr
	var guest func(uintptr, uintptr, uint32, *uintptr) int32
	var parse func(uintptr, uint32, *uintptr) int32
	var valid func(uintptr, uint32, uintptr) int32
	purego.RegisterLibFunc(&release, cf, "CFRelease")
	purego.RegisterLibFunc(&data, cf, "CFDataCreate")
	purego.RegisterLibFunc(&plist, cf, "CFPropertyListCreateWithData")
	purego.RegisterLibFunc(&str, cf, "CFStringCreateWithCString")
	purego.RegisterLibFunc(&guest, sec, "SecCodeCopyGuestWithAttributes")
	purego.RegisterLibFunc(&parse, sec, "SecRequirementCreateWithString")
	purego.RegisterLibFunc(&valid, sec, "SecCodeCheckValidity")
	xml := `<plist version="1.0"><dict><key>audit</key><data>` + base64.StdEncoding.EncodeToString(token[:]) + `</data></dict></plist>`
	raw := data(0, xml, len(xml))
	if raw == 0 {
		return false
	}
	defer release(raw)
	attrs := plist(0, raw, 0, 0, 0)
	if attrs == 0 {
		return false
	}
	defer release(attrs)
	text := str(0, requirement, 0x08000100)
	if text == 0 {
		return false
	}
	defer release(text)
	var code, req uintptr
	if guest(0, attrs, 0, &code) != 0 || code == 0 {
		return false
	}
	defer release(code)
	if parse(text, 0, &req) != 0 || req == 0 {
		return false
	}
	defer release(req)
	return valid(code, 0, req) == 0
}
