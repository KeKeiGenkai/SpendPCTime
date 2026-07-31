// Command genicon rasterizes icon.png into multi-size PNG + ICO for Windows embedding.
package main

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"image"
	"image/png"
	"os"
	"path/filepath"

	xdraw "golang.org/x/image/draw"
)

func main() {
	root := "."
	if len(os.Args) > 1 {
		root = os.Args[1]
	}
	srcPath := filepath.Join(root, "icon.png")
	if _, err := os.Stat(srcPath); err != nil {
		fatal(fmt.Errorf("icon.png not found at %s", srcPath))
	}

	src, err := readPNG(srcPath)
	if err != nil {
		fatal(err)
	}

	outDir := filepath.Join(root, "assets")
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		fatal(err)
	}
	embedDir := filepath.Join(root, "internal", "assets")
	if err := os.MkdirAll(embedDir, 0o755); err != nil {
		fatal(err)
	}

	sizes := []int{16, 32, 48, 64, 128, 256}
	imgs := make([]image.Image, 0, len(sizes))
	for _, sz := range sizes {
		imgs = append(imgs, resizeImage(src, sz))
	}

	embedPNG := filepath.Join(embedDir, "icon.png")
	if err := writePNG(embedPNG, imgs[len(imgs)-1]); err != nil {
		fatal(err)
	}
	pngPath := filepath.Join(outDir, "icon.png")
	if err := writePNG(pngPath, imgs[len(imgs)-1]); err != nil {
		fatal(err)
	}
	icoPath := filepath.Join(outDir, "icon.ico")
	if err := writeICO(icoPath, imgs); err != nil {
		fatal(err)
	}

	fmt.Println("wrote", embedPNG)
	fmt.Println("wrote", pngPath)
	fmt.Println("wrote", icoPath)
}

func readPNG(path string) (image.Image, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	return png.Decode(f)
}

func resizeImage(src image.Image, size int) image.Image {
	dst := image.NewNRGBA(image.Rect(0, 0, size, size))
	xdraw.CatmullRom.Scale(dst, dst.Bounds(), src, src.Bounds(), xdraw.Over, nil)
	return dst
}

func writePNG(path string, img image.Image) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	return png.Encode(f, img)
}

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

	_ = binary.Write(f, binary.LittleEndian, uint16(0))
	_ = binary.Write(f, binary.LittleEndian, uint16(1))
	_ = binary.Write(f, binary.LittleEndian, uint16(len(entries)))
	for _, e := range entries {
		_ = binary.Write(f, binary.LittleEndian, e.w)
		_ = binary.Write(f, binary.LittleEndian, e.h)
		_ = binary.Write(f, binary.LittleEndian, uint8(0))
		_ = binary.Write(f, binary.LittleEndian, uint8(0))
		_ = binary.Write(f, binary.LittleEndian, uint16(1))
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
