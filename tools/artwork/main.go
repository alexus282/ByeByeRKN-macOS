// Build the .icns representations and the menu-bar images from the original
// application artwork. Run from the project root after decoding the WebP.
package main

import (
	"bytes"
	"encoding/binary"
	"image"
	"image/color"
	"image/png"
	"math"
	"os"
)

func check(err error) {
	if err != nil {
		panic(err)
	}
}
func encode(img image.Image) []byte { var b bytes.Buffer; check(png.Encode(&b, img)); return b.Bytes() }

func launcher(src image.Image, n int) image.Image {
	out := image.NewNRGBA(image.Rect(0, 0, n, n))
	extent := float64(src.Bounds().Dx())
	// The same physical footprint as a Big Sur-style icon in its transparent canvas.
	size := .805
	if n <= 64 {
		size = .87
	}
	pow := func(x float64) float64 { return math.Pow(math.Abs(x), 4.55) }
	k := max(2, 1254/n)
	for y := range n {
		for x := range n {
			var red, green, blue, alpha float64
			for i := range k {
				for j := range k {
					u := ((float64(x)+(float64(i)+.5)/float64(k))/float64(n) - .5) / size
					v := ((float64(y)+(float64(j)+.5)/float64(k))/float64(n) - .5) / size
					d := math.Pow(pow(u*2)+pow(v*2), 1/4.55)
					if d > 1 {
						shade := math.Max(0, math.Pow(pow(u*2)+pow((v-.019)*2), 1/4.55)-1)
						alpha += .28 * math.Exp(-shade*shade*310)
						continue
					}
					r, g, b, _ := src.At(int((u+.5)*extent), int((v+.5)*extent)).RGBA()
					glow := .32 * math.Max(0, 1-(1-d)*135) * (.68 - v*.6)
					red += float64(r>>8)*(1-glow) + 255*glow
					green += float64(g>>8)*(1-glow) + 255*glow
					blue += float64(b>>8)*(1-glow) + 255*glow
					alpha++
				}
			}
			if alpha > 0 {
				out.SetNRGBA(x, y, color.NRGBA{uint8(red / alpha), uint8(green / alpha), uint8(blue / alpha), uint8(255*alpha/float64(k*k) + .5)})
			}
		}
	}
	return out
}

func segment(x, y, x0, y0, x1, y1 float64) float64 {
	a, b := x1-x0, y1-y0
	t := min(1., max(0., ((x-x0)*a+(y-y0)*b)/(a*a+b*b)))
	return math.Hypot(x-x0-a*t, y-y0-b*t)
}

func shield(state string) image.Image {
	out := image.NewNRGBA(image.Rect(0, 0, 80, 80))
	inside := func(x, y, scale float64) bool {
		u, v := math.Abs(x-10)/scale, (y-10)/scale+10
		return u < 8.25 && v > 0.62+2.1*math.Pow(u/8.25, 1.65) && v < 19.46-11.7*(1-math.Sqrt(1-math.Pow(u/8.25, 1.35))) && math.Hypot(max(u-6.92, 0), min(v-3.98, 0)) < 1.54
	}
	for y := range 80 {
		for x := range 80 {
			var a int
			for j := range 4 {
				for i := range 4 {
					u, v := (float64(x*4+i)+.5)/16, (float64(y*4+j)+.5)/16
					if !inside(u, v, 1) {
						continue
					}
					cutout := inside(u, v, .78)
					switch state {
					case "connected":
						cutout = min(segment(u, v, 5.9, 9.8, 8.8, 12.6), segment(u, v, 8.8, 12.6, 14.1, 6.9)) < 1.03
					case "working":
						cutout = cutout && u >= 10
					case "error":
						cutout = segment(u, v, 10, 5.5, 10, 10.1) < 1 || math.Hypot(u-10, v-13.25) < 1.1
					}
					if !cutout {
						a += 255
					}
				}
			}
			if a > 0 {
				out.SetNRGBA(x, y, color.NRGBA{A: uint8(a / 16)})
			}
		}
	}
	return out
}

func main() {
	f, e := os.Open(".build/launcher.png")
	check(e)
	defer f.Close()
	source, e := png.Decode(f)
	check(e)
	var icns bytes.Buffer
	icns.WriteString("icns0000")
	for _, s := range []struct {
		n    int
		tags []string
	}{
		{16, []string{"icp4"}}, {32, []string{"icp5", "ic11"}}, {64, []string{"icp6", "ic12"}},
		{128, []string{"ic07"}}, {256, []string{"ic08", "ic13"}}, {512, []string{"ic09", "ic14"}}, {1024, []string{"ic10"}},
	} {
		data := encode(launcher(source, s.n))
		if s.n == 256 {
			check(os.WriteFile(".build/dock.png", data, 0644))
		}
		for _, id := range s.tags {
			icns.WriteString(id)
			check(binary.Write(&icns, binary.BigEndian, uint32(8+len(data))))
			icns.Write(data)
		}
	}
	binary.BigEndian.PutUint32(icns.Bytes()[4:], uint32(icns.Len()))
	check(os.WriteFile("assets/AppIcon.icns", icns.Bytes(), 0644))
	for _, s := range []string{"idle", "working", "connected", "error"} {
		check(os.WriteFile("cmd/app/tray/"+s+".png", encode(shield(s)), 0644))
	}
}
