//go:build windows

package collector

import (
	"path/filepath"
	"strings"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	modKernel32                    = windows.NewLazySystemDLL("kernel32.dll")
	procQueryFullProcessImageNameW = modKernel32.NewProc("QueryFullProcessImageNameW")
)

func listRunning() ([]ProcessInfo, error) {
	snapshot, err := windows.CreateToolhelp32Snapshot(windows.TH32CS_SNAPPROCESS, 0)
	if err != nil {
		return nil, err
	}
	defer windows.CloseHandle(snapshot)

	var pe windows.ProcessEntry32
	pe.Size = uint32(unsafe.Sizeof(pe))
	if err := windows.Process32First(snapshot, &pe); err != nil {
		return nil, err
	}

	var out []ProcessInfo
	seen := map[string]struct{}{}
	for {
		name := windows.UTF16ToString(pe.ExeFile[:])
		path := queryImagePath(pe.ProcessID)
		if path == "" {
			path = name
		}
		key := strings.ToLower(path)
		if _, ok := seen[key]; !ok {
			seen[key] = struct{}{}
			display := name
			if display == "" {
				display = filepath.Base(path)
			}
			out = append(out, ProcessInfo{PID: pe.ProcessID, ExePath: path, Name: display})
		}
		err := windows.Process32Next(snapshot, &pe)
		if err != nil {
			break
		}
	}
	return out, nil
}

func queryImagePath(pid uint32) string {
	if pid == 0 {
		return ""
	}
	h, err := windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION, false, pid)
	if err != nil {
		return ""
	}
	defer windows.CloseHandle(h)

	buf := make([]uint16, windows.MAX_PATH)
	size := uint32(len(buf))
	r1, _, _ := procQueryFullProcessImageNameW.Call(uintptr(h), 0, uintptr(unsafe.Pointer(&buf[0])), uintptr(unsafe.Pointer(&size)))
	if r1 == 0 {
		return ""
	}
	return syscall.UTF16ToString(buf[:size])
}
