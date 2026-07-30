// Command genicon rasterizes icon.svg into PNG + ICO for Windows embedding.
package main

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"image"
	"image/png"
	"os"
	"path/filepath"

	"github.com/srwiley/oksvg"
	"github.com/srwiley/rasterx"
)

func main() {
	root := "."
	if len(os.Args) > 1 {
		root = os.Args[1]
	}
	svgPath := filepath.Join(root, "icon.svg")
	outDir := filepath.Join(root, "assets")
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		fatal(err)
	}

	sizes := []int{16, 32, 48, 64, 128, 256}
	imgs := make([]image.Image, 0, len(sizes))
	for _, sz := range sizes {
		img, err := rasterSVG(svgPath, sz)
		if err != nil {
			fatal(err)
		}
		imgs = append(imgs, img)
	}

	pngPath := filepath.Join(outDir, "icon.png")
	if err := writePNG(pngPath, imgs[len(imgs)-1]); err != nil {
		fatal(err)
	}

	icoPath := filepath.Join(outDir, "icon.ico")
	if err := writeICO(icoPath, imgs); err != nil {
		fatal(err)
	}

	fmt.Println("wrote", pngPath)
	fmt.Println("wrote", icoPath)
}

func rasterSVG(path string, size int) (image.Image, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	icon, err := oksvg.ReadIconStream(f)
	if err != nil {
		return nil, err
	}
	icon.SetTarget(0, 0, float64(size), float64(size))
	rgba := image.NewRGBA(image.Rect(0, 0, size, size))
	scanner := rasterx.NewScannerGV(size, size, rgba, rgba.Bounds())
	raster := rasterx.NewDasher(size, size, scanner)
	icon.Draw(raster, 1)
	return rgba, nil
}

func writePNG(path string, img image.Image) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	return png.Encode(f, img)
}

// writeICO writes a multi-size ICO (PNG-compressed images, Vista+).
func writeICO(path string, imgs []image.Image) error {
	type entry struct {
		w, h uint8
		png  []byte
		off  uint32
	}
	entries := make([]entry, len(imgs))
	offset := uint32(6 + 16*len(imgs))
	for i, img := range imgs {
		var buf bytes.Buffer
		if err := png.Encode(&buf, img); err != nil {
			return err
		}
		b := img.Bounds()
		w, h := b.Dx(), b.Dy()
		wb, hb := uint8(w), uint8(h)
		if w >= 256 {
			wb = 0
		}
		if h >= 256 {
			hb = 0
		}
		entries[i] = entry{w: wb, h: hb, png: buf.Bytes(), off: offset}
		offset += uint32(len(buf.Bytes()))
	}

	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()

	// ICONDIR
	_ = binary.Write(f, binary.LittleEndian, uint16(0))
	_ = binary.Write(f, binary.LittleEndian, uint16(1))
	_ = binary.Write(f, binary.LittleEndian, uint16(len(entries)))
	for _, e := range entries {
		_ = binary.Write(f, binary.LittleEndian, e.w)
		_ = binary.Write(f, binary.LittleEndian, e.h)
		_ = binary.Write(f, binary.LittleEndian, uint8(0))  // colors
		_ = binary.Write(f, binary.LittleEndian, uint8(0))  // reserved
		_ = binary.Write(f, binary.LittleEndian, uint16(1)) // planes
		_ = binary.Write(f, binary.LittleEndian, uint16(32))
		_ = binary.Write(f, binary.LittleEndian, uint32(len(e.png)))
		_ = binary.Write(f, binary.LittleEndian, e.off)
	}
	for _, e := range entries {
		if _, err := f.Write(e.png); err != nil {
			return err
		}
	}
	return nil
}

func fatal(err error) {
	fmt.Fprintln(os.Stderr, err)
	os.Exit(1)
}
