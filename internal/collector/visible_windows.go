//go:build windows

package collector

import (
	"strings"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	modUser32              = windows.NewLazySystemDLL("user32.dll")
	procEnumWindows        = modUser32.NewProc("EnumWindows")
	procIsWindowVisible    = modUser32.NewProc("IsWindowVisible")
	procGetWindow          = modUser32.NewProc("GetWindow")
	procGetWindowTextLenW  = modUser32.NewProc("GetWindowTextLengthW")
	procGetWindowThreadPID = modUser32.NewProc("GetWindowThreadProcessId")
)

const gwOwner = 4

// pathsWithVisibleWindows returns lowercased full image paths that own at least
// one visible top-level window (not a child/owned tool window).
func pathsWithVisibleWindows() map[string]struct{} {
	pids := pidsWithVisibleWindows()
	out := make(map[string]struct{}, len(pids))
	for pid := range pids {
		path := queryImagePath(pid)
		if path == "" {
			continue
		}
		out[strings.ToLower(path)] = struct{}{}
	}
	return out
}

func pidsWithVisibleWindows() map[uint32]struct{} {
	out := map[uint32]struct{}{}
	cb := syscall.NewCallback(func(hwnd uintptr, _ uintptr) uintptr {
		vis, _, _ := procIsWindowVisible.Call(hwnd)
		if vis == 0 {
			return 1
		}
		owner, _, _ := procGetWindow.Call(hwnd, uintptr(gwOwner))
		if owner != 0 {
			return 1
		}
		// Skip untitled helper windows (reduces tray/broker noise).
		n, _, _ := procGetWindowTextLenW.Call(hwnd)
		if n == 0 {
			return 1
		}
		var pid uint32
		procGetWindowThreadPID.Call(hwnd, uintptr(unsafe.Pointer(&pid)))
		if pid != 0 {
			out[pid] = struct{}{}
		}
		return 1
	})
	procEnumWindows.Call(cb, 0)
	return out
}
