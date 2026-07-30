//go:build windows

package singleinstance

import (
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	user32                  = windows.NewLazySystemDLL("user32.dll")
	procFindWindowW         = user32.NewProc("FindWindowW")
	procShowWindow          = user32.NewProc("ShowWindow")
	procSetForegroundWindow = user32.NewProc("SetForegroundWindow")
	procIsIconic            = user32.NewProc("IsIconic")
)

const (
	swRestore = 9
	swShow    = 5
)

func acquire(name string) (func(), bool) {
	namePtr, err := windows.UTF16PtrFromString("Local\\" + name)
	if err != nil {
		return func() {}, true
	}
	mu, err := windows.CreateMutex(nil, false, namePtr)
	if err == windows.ERROR_ALREADY_EXISTS {
		if mu != 0 {
			_ = windows.CloseHandle(mu)
		}
		return func() {}, false
	}
	if mu == 0 {
		return func() {}, true
	}
	return func() { _ = windows.CloseHandle(mu) }, true
}

// ActivateExistingWindow brings a window with the given title to the front.
func ActivateExistingWindow(title string) bool {
	titlePtr, err := windows.UTF16PtrFromString(title)
	if err != nil {
		return false
	}
	hwnd, _, _ := procFindWindowW.Call(0, uintptr(unsafe.Pointer(titlePtr)))
	if hwnd == 0 {
		return false
	}
	iconic, _, _ := procIsIconic.Call(hwnd)
	if iconic != 0 {
		procShowWindow.Call(hwnd, swRestore)
	} else {
		procShowWindow.Call(hwnd, swShow)
	}
	procSetForegroundWindow.Call(hwnd)
	return true
}

// NotifyAlreadyRunning shows a short message if the window could not be activated.
func NotifyAlreadyRunning() {
	user32.NewProc("MessageBoxW").Call(
		0,
		uintptr(unsafe.Pointer(syscall.StringToUTF16Ptr("SpendPCTime уже запущен.\n\nЕсли окна не видно — посмотри иконку в трее (около часов) и нажми Open."))),
		uintptr(unsafe.Pointer(syscall.StringToUTF16Ptr("SpendPCTime"))),
		0x40, // MB_ICONINFORMATION
	)
}
