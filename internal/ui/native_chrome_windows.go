//go:build windows

package ui

import (
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	modUser32  = windows.NewLazySystemDLL("user32.dll")
	modDwm     = windows.NewLazySystemDLL("dwmapi.dll")
	procFindW  = modUser32.NewProc("FindWindowW")
	procDwmSet = modDwm.NewProc("DwmSetWindowAttribute")
)

const (
	dwmwaUseImmersiveDarkMode = 20
	dwmwaCaptionColor         = 35 // Win11+
	dwmwaBorderColor          = 34
	dwmwaTextColor            = 36
)

// applyNativeWindowChrome tints the OS title bar to match the app theme (Win10/11).
func applyNativeWindowChrome(title string, dark bool) {
	hwnd := findWindowByTitle(title)
	if hwnd == 0 {
		return
	}
	var useDark int32
	if dark {
		useDark = 1
	}
	_, _, _ = procDwmSet.Call(hwnd, uintptr(dwmwaUseImmersiveDarkMode), uintptr(unsafe.Pointer(&useDark)), unsafe.Sizeof(useDark))

	// Caption/border colors: COLORREF 0x00BBGGRR
	var caption, border, text uint32
	if dark {
		caption = 0x00221C18 // #181C22 → BGR
		border = 0x00221C18
		text = 0x00F1ECE8
	} else {
		caption = 0x00F6F2EE // #EEF2F6 → BGR
		border = 0x00F6F2EE
		text = 0x0037291F
	}
	_, _, _ = procDwmSet.Call(hwnd, uintptr(dwmwaCaptionColor), uintptr(unsafe.Pointer(&caption)), unsafe.Sizeof(caption))
	_, _, _ = procDwmSet.Call(hwnd, uintptr(dwmwaBorderColor), uintptr(unsafe.Pointer(&border)), unsafe.Sizeof(border))
	_, _, _ = procDwmSet.Call(hwnd, uintptr(dwmwaTextColor), uintptr(unsafe.Pointer(&text)), unsafe.Sizeof(text))
}

func findWindowByTitle(title string) uintptr {
	p, err := syscall.UTF16PtrFromString(title)
	if err != nil {
		return 0
	}
	r, _, _ := procFindW.Call(0, uintptr(unsafe.Pointer(p)))
	return r
}
