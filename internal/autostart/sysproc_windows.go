//go:build windows

package autostart

import "syscall"

func hiddenSysProc() *syscall.SysProcAttr {
	return &syscall.SysProcAttr{HideWindow: true}
}
