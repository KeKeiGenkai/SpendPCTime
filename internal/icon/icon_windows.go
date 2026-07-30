//go:build windows

package icon

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"path/filepath"
	"syscall"
	"unsafe"

	"fyne.io/fyne/v2"
	"golang.org/x/sys/windows"
)

var (
	shell32                = windows.NewLazySystemDLL("shell32.dll")
	user32                 = windows.NewLazySystemDLL("user32.dll")
	gdi32                  = windows.NewLazySystemDLL("gdi32.dll")
	procExtractIconExW     = shell32.NewProc("ExtractIconExW")
	procDestroyIcon        = user32.NewProc("DestroyIcon")
	procGetIconInfo        = user32.NewProc("GetIconInfo")
	procDeleteObject       = gdi32.NewProc("DeleteObject")
	procGetObjectW         = gdi32.NewProc("GetObjectW")
	procGetDIBits          = gdi32.NewProc("GetDIBits")
	procCreateCompatibleDC = gdi32.NewProc("CreateCompatibleDC")
	procDeleteDC           = gdi32.NewProc("DeleteDC")
	procSelectObject       = gdi32.NewProc("SelectObject")
	procGetDC              = user32.NewProc("GetDC")
	procReleaseDC          = user32.NewProc("ReleaseDC")
)

type iconInfo struct {
	FIcon    int32
	XHotspot uint32
	YHotspot uint32
	HbmMask  windows.Handle
	HbmColor windows.Handle
}

type bitmap struct {
	Type       int32
	Width      int32
	Height     int32
	WidthBytes int32
	Planes     uint16
	BitsPixel  uint16
	Bits       *byte
}

type bitmapInfoHeader struct {
	Size          uint32
	Width         int32
	Height        int32
	Planes        uint16
	BitCount      uint16
	Compression   uint32
	SizeImage     uint32
	XPelsPerMeter int32
	YPelsPerMeter int32
	ClrUsed       uint32
	ClrImportant  uint32
}

func extract(exePath string) fyne.Resource {
	pngBytes, err := exeToPNG(exePath, 32)
	if err != nil || len(pngBytes) == 0 {
		return nil
	}
	return fyne.NewStaticResource(filepath.Base(exePath)+".png", pngBytes)
}

func exeToPNG(path string, size int) ([]byte, error) {
	p, err := windows.UTF16PtrFromString(path)
	if err != nil {
		return nil, err
	}
	var large, small windows.Handle
	r, _, _ := procExtractIconExW.Call(uintptr(unsafe.Pointer(p)), 0, uintptr(unsafe.Pointer(&large)), uintptr(unsafe.Pointer(&small)), 1)
	if r == 0 {
		return nil, fmt.Errorf("no icon")
	}
	hicon := large
	if hicon == 0 {
		hicon = small
	}
	if small != 0 && small != hicon {
		procDestroyIcon.Call(uintptr(small))
	}
	if hicon == 0 {
		return nil, fmt.Errorf("nil icon")
	}
	defer procDestroyIcon.Call(uintptr(hicon))

	img, err := hiconToImage(hicon, size)
	if err != nil {
		return nil, err
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func hiconToImage(hicon windows.Handle, size int) (image.Image, error) {
	var ii iconInfo
	r, _, _ := procGetIconInfo.Call(uintptr(hicon), uintptr(unsafe.Pointer(&ii)))
	if r == 0 {
		return nil, fmt.Errorf("GetIconInfo failed")
	}
	if ii.HbmMask != 0 {
		procDeleteObject.Call(uintptr(ii.HbmMask))
	}
	hbm := ii.HbmColor
	if hbm == 0 {
		return nil, fmt.Errorf("no color bitmap")
	}
	defer procDeleteObject.Call(uintptr(hbm))

	var bm bitmap
	procGetObjectW.Call(uintptr(hbm), unsafe.Sizeof(bm), uintptr(unsafe.Pointer(&bm)))
	w, h := int(bm.Width), int(bm.Height)
	if w <= 0 || h <= 0 {
		w, h = size, size
	}

	hdcScreen, _, _ := procGetDC.Call(0)
	hdc, _, _ := procCreateCompatibleDC.Call(hdcScreen)
	defer procDeleteDC.Call(hdc)
	defer procReleaseDC.Call(0, hdcScreen)
	procSelectObject.Call(hdc, uintptr(hbm))

	bi := bitmapInfoHeader{
		Size:     uint32(unsafe.Sizeof(bitmapInfoHeader{})),
		Width:    int32(w),
		Height:   -int32(h), // top-down
		Planes:   1,
		BitCount: 32,
	}
	buf := make([]byte, w*h*4)
	ret, _, _ := procGetDIBits.Call(hdc, uintptr(hbm), 0, uintptr(h), uintptr(unsafe.Pointer(&buf[0])), uintptr(unsafe.Pointer(&bi)), 0)
	if ret == 0 {
		return nil, fmt.Errorf("GetDIBits failed")
	}

	img := image.NewNRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			i := (y*w + x) * 4
			// BGRA
			img.SetNRGBA(x, y, color.NRGBA{R: buf[i+2], G: buf[i+1], B: buf[i], A: buf[i+3]})
		}
	}
	_ = syscall.Handle(0)
	return img, nil
}
