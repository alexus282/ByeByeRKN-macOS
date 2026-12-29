package main

import (
	"bytes"
	"encoding/binary"
	"testing"

	"github.com/leaanthony/dmg/hfsplus"
)

func TestFinderLayout(t *testing.T) {
	root := &hfsplus.Entry{Name: app, Kind: hfsplus.KindDir}
	v := installer(root, []byte("icns"))
	if v.Name != volumeName || !v.CaseSensitive {
		t.Fatal("missing Unicode volume title")
	}
	files := map[string]*hfsplus.Entry{}
	for _, entry := range v.Children {
		files[entry.Name] = entry
	}
	if len(files) != 4 || files[app] != root || files[".VolumeIcon.icns"] == nil || files[".DS_Store"] == nil {
		t.Fatal("unexpected DMG files")
	}
	link := files["Applications"]
	if link == nil || link.Kind != hfsplus.KindSymlink || link.Target != "/Applications" {
		t.Fatal("missing drag-to-install target")
	}
	ds := files[".DS_Store"].Data
	if bytes.Contains(ds, []byte("backgroundImageAlias")) || !bytes.Contains(ds, []byte("{480, 258}")) {
		t.Fatal("expected a solid Finder background and a compact window")
	}
	for _, x := range []uint32{128, 352} {
		pos := binary.BigEndian.AppendUint32(nil, x)
		pos = binary.BigEndian.AppendUint32(pos, 104)
		if !bytes.Contains(ds, pos) {
			t.Fatalf("no icon at x=%d", x)
		}
	}
	if _, err := hfsplus.Build(v); err != nil {
		t.Fatal(err)
	}
}
