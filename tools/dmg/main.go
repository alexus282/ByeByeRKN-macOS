// Build a drag-to-install image directly from the distribution archive.
// Windows does not preserve POSIX executable bits when extracting a ZIP.
package main

import (
	"archive/zip"
	"bytes"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"strings"
	"time"

	"github.com/leaanthony/dmg/dsstore"
	"github.com/leaanthony/dmg/hfsplus"
	"github.com/leaanthony/dmg/udif"
)

const app = "ByeByeRKN.app"

func must(err error) {
	if err != nil {
		panic(err)
	}
}

func bundle(file string) (*hfsplus.Entry, []byte) {
	z, err := zip.OpenReader(file)
	must(err)
	defer z.Close()
	root := &hfsplus.Entry{Name: app, Kind: hfsplus.KindDir}
	folders := map[string]*hfsplus.Entry{app: root}
	var folder func(string) *hfsplus.Entry
	folder = func(s string) *hfsplus.Entry {
		if v := folders[s]; v != nil {
			return v
		}
		parent := folder(path.Dir(s))
		ent := &hfsplus.Entry{Name: path.Base(s), Kind: hfsplus.KindDir}
		folders[s] = ent
		parent.Children = append(parent.Children, ent)
		return ent
	}
	var icon []byte
	executable := 0
	for _, f := range z.File {
		if !fs.ValidPath(f.Name) || !strings.HasPrefix(f.Name, app+"/Contents/") || !f.Mode().IsRegular() {
			panic("unexpected archive entry")
		}
		dir := folder(path.Dir(f.Name))
		r, e := f.Open()
		must(e)
		data, e := io.ReadAll(r)
		must(e)
		must(r.Close())
		if f.Name == app+"/Contents/Resources/AppIcon.icns" {
			icon = data
		}
		mode := f.Mode().Perm()
		if path.Dir(f.Name) == app+"/Contents/MacOS" {
			if mode != 0755 {
				panic("missing executable permissions")
			}
			executable++
		}
		dir.Children = append(dir.Children, &hfsplus.Entry{Name: path.Base(f.Name), Kind: hfsplus.KindFile, Mode: uint16(mode), Data: data})
	}
	if len(icon) == 0 || executable != 4 {
		panic("incomplete app")
	}
	return root, icon
}

const volumeName = "ByeByeRKN → Applications"

// Let Finder draw both icons and their localized labels. The title carries
// the instruction so no artwork or coordinates depend on the display DPI.
func installer(root *hfsplus.Entry, icon []byte) *hfsplus.Volume {
	s := dsstore.New()
	s.SetWindowSettings(dsstore.WindowSettings{Left: 220, Top: 160, Right: 700, Bottom: 418})
	s.SetIconViewOptions(dsstore.IconViewOptions{
		IconSize: 112, TextSize: 13, GridSpace: 100,
		LabelOnBottom: true, ShowIconPreview: true,
		BackgroundType: dsstore.BackgroundColor,
		BackgroundRed:  0.965, BackgroundGreen: 0.965, BackgroundBlue: 0.975,
	})
	s.SetIconPosition(app, 128, 104)
	s.SetIconPosition("Applications", 352, 104)
	var store bytes.Buffer
	must(s.WriteTo(&store))
	// The HFSX writer supports Unicode volume names. HFS+ in this
	// library only accepts ASCII. The mounted image is read-only.
	return &hfsplus.Volume{Name: volumeName, CaseSensitive: true, CreatedAt: time.Now(), RootFinderFlags: 0x0400, Children: []*hfsplus.Entry{
		root, {Name: "Applications", Kind: hfsplus.KindSymlink, Target: "/Applications"},
		{Name: ".VolumeIcon.icns", Kind: hfsplus.KindFile, Data: icon},
		{Name: ".DS_Store", Kind: hfsplus.KindFile, Data: store.Bytes()},
	}}
}

func main() {
	if len(os.Args) != 3 {
		panic("expected: app.zip output.dmg")
	}
	root, icon := bundle(os.Args[1])
	vol := installer(root, icon)
	image, err := hfsplus.Build(vol)
	must(err)
	out, err := os.Create(os.Args[2])
	must(err)
	err = udif.Build(out, image, "whole disk (Apple_HFS : 0)")
	must(out.Close())
	must(err)
	fmt.Println("DMG:", os.Args[2])
}
