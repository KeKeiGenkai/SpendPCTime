package assets

import (
	"bytes"
	_ "embed"
	"image"
	"image/color"
	"image/png"
	"sync"

	"fyne.io/fyne/v2"
)

//go:embed icon.png
var IconPNG []byte

// AppIcon is the default (dark-on-transparent) brand icon — best on light UI.
var AppIcon = fyne.NewStaticResource("icon.png", IconPNG)

var (
	invOnce sync.Once
	invIcon fyne.Resource
)

// IconForTheme returns a light inverted icon on dark UI so the mark stays visible.
func IconForTheme(dark bool) fyne.Resource {
	if !dark {
		return AppIcon
	}
	invOnce.Do(func() {
		invIcon = invertPNGResource(IconPNG, "icon-inv.png")
		if invIcon == nil {
			invIcon = AppIcon
		}
	})
	return invIcon
}

func invertPNGResource(src []byte, name string) fyne.Resource {
	img, err := png.Decode(bytes.NewReader(src))
	if err != nil {
		return nil
	}
	b := img.Bounds()
	out := image.NewNRGBA(b)
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			r, g, bl, a := img.At(x, y).RGBA()
			// color.Color.RGBA is 16-bit; keep alpha, invert RGB.
			if a == 0 {
				out.SetNRGBA(x, y, color.NRGBA{})
				continue
			}
			out.SetNRGBA(x, y, color.NRGBA{
				R: uint8(255 - (r >> 8)),
				G: uint8(255 - (g >> 8)),
				B: uint8(255 - (bl >> 8)),
				A: uint8(a >> 8),
			})
		}
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, out); err != nil {
		return nil
	}
	return fyne.NewStaticResource(name, buf.Bytes())
}
