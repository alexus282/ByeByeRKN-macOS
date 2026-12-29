package main

// Only an ordinary app launch can initiate installation. A saved attempt
// suppresses repeated prompts after cancellation or deliberate removal.
// An installed but incompatible helper gets one update offer per build.
func shouldInstallHelper(state, attempted, build string) bool {
	switch state {
	case "available":
		return attempted == ""
	case "outdated":
		return attempted != build && attempted != "removed"
	}
	return false
}

// A background reconnect must never trigger temporary authorization.
// Keep a single pending request only while macOS is processing setup.
type launchConnection struct{ pending bool }

func (a *launchConnection) ready(state string, failed bool) bool {
	if !a.pending {
		return false
	}
	if !failed && (state == "approval" || state == "busy") {
		return false
	}
	a.pending = false
	return !failed && state == "enabled"
}

// A temporary session remains available after declining setup or when
// running a portable copy. A registered helper must never silently fall
// back to another administrator prompt.
func allowTemporary(state string) bool {
	return state == "available" || state == "move"
}
