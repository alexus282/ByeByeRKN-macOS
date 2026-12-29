package main

import (
	"os/exec"
	"path/filepath"
	"testing"
)

// Compile only. Never execute an installer or invoke an authorization prompt.
func TestHelperScriptSyntax(t *testing.T) {
	target := filepath.Join(t.TempDir(), "helper.scpt")
	if log, err := exec.Command("/usr/bin/osacompile", "-o", target, "-e", manageScript).CombinedOutput(); err != nil {
		t.Fatalf("osacompile: %v %s", err, log)
	}
}
