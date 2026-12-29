package main

import (
	"os/exec"
	"path/filepath"
	"testing"
)

// Compile but never run the prompt. This catches syntax regressions on macOS
// without requesting administrator privileges or creating a network device.
func TestAuthorizationScriptCompiles(t *testing.T) {
	output := filepath.Join(t.TempDir(), "authorize.scpt")
	if log, err := exec.Command("/usr/bin/osacompile", "-o", output, "-e", authorize).CombinedOutput(); err != nil {
		t.Fatalf("osacompile: %v %s", err, log)
	}
}
