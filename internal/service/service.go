// Package service defines the on-demand macOS service shared by the app,
// network core and privileged helper. It does not open a TCP/UDP port.
package service

import (
	"encoding/hex"
	"fmt"
	"strings"
)

const (
	Label          = "com.dostup.byebyerkn.macos.network"
	Socket         = "/var/run/" + Label + ".sock"
	PlistName      = Label + ".plist"
	InstalledPlist = "/Library/LaunchDaemons/" + PlistName
	InstalledTool  = "/Library/PrivilegedHelperTools/" + Label
)

// These cdhashes come from the two signed core slices at bundle build time.
// Never derive the caller requirement from a file supplied by the client.
func Requirement(hashes string) string {
	parts := strings.Split(hashes, ",")
	if len(parts) != 2 {
		return ""
	}
	for _, part := range parts {
		if len(part) != 40 {
			return ""
		}
		if _, err := hex.DecodeString(part); err != nil {
			return ""
		}
	}
	return fmt.Sprintf(`(cdhash H"%s") or (cdhash H"%s")`, parts[0], parts[1])
}

// Launchd owns the Unix socket. The helper starts only on demand and checks
// the foreground user's UID, peer audit token and code signature itself.
func LocalPlist(owner uint32) string {
	if owner == 0 {
		return ""
	}
	return fmt.Sprintf(`<?xml version="1.0" encoding="UTF-8"?>
<plist version="1.0"><dict>
<key>Label</key><string>%s</string>
<key>ProgramArguments</key><array><string>%s</string><string>--service</string><string>%d</string></array>
<key>AssociatedBundleIdentifiers</key><array><string>com.dostup.byebyerkn.macos</string></array>
<key>Sockets</key><dict><key>Control</key><dict>
<key>SockPathName</key><string>%s</string>
<key>SockPathMode</key><integer>438</integer>
<key>SockType</key><string>stream</string>
</dict></dict>
</dict></plist>
`, Label, InstalledTool, owner, Socket)
}
