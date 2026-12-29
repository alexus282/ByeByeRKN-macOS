package service

import (
	"encoding/xml"
	"strings"
	"testing"
)

func TestRequirement(t *testing.T) {
	a, b := strings.Repeat("ab", 20), strings.Repeat("cd", 20)
	want := `(cdhash H"` + a + `") or (cdhash H"` + b + `")`
	if got := Requirement(a + "," + b); got != want {
		t.Fatalf("unexpected requirement %q", got)
	}
	for _, bad := range []string{"", a, a + "," + b + ",", a + "," + b[:39], a + ",z" + b[1:], a + "," + `" or true` + b[9:]} {
		if Requirement(bad) != "" {
			t.Fatalf("unexpectedly accepted %q", bad)
		}
	}
}

func TestLocalLaunchDaemon(t *testing.T) {
	if LocalPlist(0) != "" {
		t.Fatal("local registration needs a console user")
	}
	doc := LocalPlist(501)
	var plist struct {
		XMLName xml.Name `xml:"plist"`
		Args    []string `xml:"dict>array>string"`
	}
	if err := xml.Unmarshal([]byte(doc), &plist); err != nil {
		t.Fatal(err)
	}
	if len(plist.Args) < 3 || plist.Args[0] != InstalledTool || plist.Args[1] != "--service" || plist.Args[2] != "501" {
		t.Fatalf("bad launch arguments %v", plist.Args)
	}
	for _, field := range []string{"<string>" + Label + "</string>", "<key>Control</key>", "<key>SockPathName</key><string>" + Socket + "</string>"} {
		if !strings.Contains(doc, field) {
			t.Fatal("missing " + field)
		}
	}
	for _, key := range []string{"SockServiceName", "RunAtLoad", "KeepAlive", "SockNodeName"} {
		if strings.Contains(doc, key) {
			t.Fatal("unexpected " + key)
		}
	}
}
