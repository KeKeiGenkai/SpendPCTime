//go:build windows

package idle

import (
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	user32               = windows.NewLazySystemDLL("user32.dll")
	procGetLastInputInfo = user32.NewProc("GetLastInputInfo")
	procOpenInputDesktop = user32.NewProc("OpenInputDesktop")
	procCloseDesktop     = user32.NewProc("CloseDesktop")
	kernel32             = windows.NewLazySystemDLL("kernel32.dll")
	procGetTickCount64   = kernel32.NewProc("GetTickCount64")
	procGetSystemMetrics = user32.NewProc("GetSystemMetrics")
)

const (
	smScreenSaverRunning = 94
	desktopReadObjects   = 0x0001
	desktopWriteObjects  = 0x0002
)

type lastInputInfo struct {
	cbSize uint32
	dwTime uint32
}

type WindowsMonitor struct{}

func New() *WindowsMonitor {
	return &WindowsMonitor{}
}

func (m *WindowsMonitor) IdleDuration() time.Duration {
	var info lastInputInfo
	info.cbSize = uint32(unsafe.Sizeof(info))
	r, _, _ := procGetLastInputInfo.Call(uintptr(unsafe.Pointer(&info)))
	if r == 0 {
		return 0
	}
	tick, _, _ := procGetTickCount64.Call()
	last := uint64(info.dwTime)
	now := uint64(tick)
	if now < last {
		// tick wrapped relative to 32-bit dwTime — approximate
		return 0
	}
	return time.Duration(now-last) * time.Millisecond
}

func (m *WindowsMonitor) SessionActive() bool {
	if screenSaverRunning() {
		return false
	}
	h, _, _ := procOpenInputDesktop.Call(0, 0, desktopReadObjects|desktopWriteObjects)
	if h == 0 {
		return false
	}
	procCloseDesktop.Call(h)
	return true
}

func screenSaverRunning() bool {
	r, _, _ := procGetSystemMetrics.Call(smScreenSaverRunning)
	return r != 0
}
