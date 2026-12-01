//go:build windows

package autostart

import (
	"encoding/binary"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"SpendPCTime/internal/appdata"

	"golang.org/x/sys/windows/registry"
)

const (
	regKey         = `Software\Microsoft\Windows\CurrentVersion\Run`
	approvedKey    = `Software\Microsoft\Windows\CurrentVersion\Explorer\StartupApproved\Run`
	taskName       = "SpendPCTime"
	approvedEnable = uint32(2)
	approvedDisable = uint32(3)
)

func isEnabled() bool {
	k, err := registry.OpenKey(registry.CURRENT_USER, regKey, registry.QUERY_VALUE)
	if err != nil {
		return false
	}
	defer k.Close()
	_, _, err = k.GetStringValue(AppName)
	return err == nil
}

func setEnabled(enabled bool, exePath string) error {
	st, err := heal(enabled, exePath)
	_ = st
	return err
}

func heal(wanted bool, canonicalExe string) (Status, error) {
	canonicalExe = strings.TrimSpace(canonicalExe)
	if canonicalExe != "" {
		if abs, err := filepath.Abs(canonicalExe); err == nil {
			canonicalExe = abs
		}
	}

	if !wanted {
		_ = deleteRun()
		_ = deleteApproved()
		_ = deleteTask()
		appdata.AppendStartupLog("autostart: disabled")
		return probe(false, canonicalExe), nil
	}

	if canonicalExe == "" {
		return probe(true, ""), fmt.Errorf("empty exe path")
	}

	if err := writeRun(canonicalExe); err != nil {
		appdata.AppendStartupLog("autostart: write Run failed: %v", err)
		return probe(true, canonicalExe), err
	}
	if err := enableApproved(); err != nil {
		appdata.AppendStartupLog("autostart: StartupApproved failed: %v", err)
		// Continue — Run still helps on some builds.
	}
	if err := ensureTask(canonicalExe); err != nil {
		appdata.AppendStartupLog("autostart: scheduled task failed: %v", err)
	}
	appdata.AppendStartupLog("autostart: healed path=%s", canonicalExe)
	return probe(true, canonicalExe), nil
}

func probe(wanted bool, canonicalExe string) Status {
	st := Status{Wanted: wanted}
	path, ok := readRun()
	st.RunPresent = ok
	st.RunPath = path
	if path != "" {
		if _, err := os.Stat(unquote(path)); err == nil {
			st.PathOK = true
		}
	}
	st.ApprovedEnabled = isApprovedEnabled()
	st.TaskPresent = taskExists()
	st.Effective = wanted && st.RunPresent && st.PathOK && st.ApprovedEnabled
	st.Message = statusMessage(st)
	return st
}

func statusMessage(st Status) string {
	if !st.Wanted {
		return ""
	}
	if st.Effective {
		return "ok"
	}
	if st.RunPresent && !st.ApprovedEnabled {
		return "disabled_by_windows"
	}
	if st.RunPresent && !st.PathOK {
		return "missing_exe"
	}
	if !st.RunPresent {
		return "not_registered"
	}
	return "broken"
}

func readRun() (string, bool) {
	k, err := registry.OpenKey(registry.CURRENT_USER, regKey, registry.QUERY_VALUE)
	if err != nil {
		return "", false
	}
	defer k.Close()
	v, _, err := k.GetStringValue(AppName)
	if err != nil {
		return "", false
	}
	return v, true
}

func writeRun(exePath string) error {
	k, err := registry.OpenKey(registry.CURRENT_USER, regKey, registry.SET_VALUE)
	if err != nil {
		return err
	}
	defer k.Close()
	return k.SetStringValue(AppName, `"`+exePath+`" /autostart`)
}

func deleteRun() error {
	k, err := registry.OpenKey(registry.CURRENT_USER, regKey, registry.SET_VALUE)
	if err != nil {
		return err
	}
	defer k.Close()
	_ = k.DeleteValue(AppName)
	return nil
}

func isApprovedEnabled() bool {
	k, err := registry.OpenKey(registry.CURRENT_USER, approvedKey, registry.QUERY_VALUE)
	if err != nil {
		return true // no key → Windows has not disabled it
	}
	defer k.Close()
	data, _, err := k.GetBinaryValue(AppName)
	if err != nil || len(data) < 4 {
		return true
	}
	status := binary.LittleEndian.Uint32(data[:4])
	return status != approvedDisable
}

func enableApproved() error {
	k, _, err := registry.CreateKey(registry.CURRENT_USER, approvedKey, registry.SET_VALUE)
	if err != nil {
		return err
	}
	defer k.Close()

	buf := make([]byte, 12)
	binary.LittleEndian.PutUint32(buf[0:4], approvedEnable)
	ft := filetimeNow()
	binary.LittleEndian.PutUint64(buf[4:12], ft)
	return k.SetBinaryValue(AppName, buf)
}

func deleteApproved() error {
	k, err := registry.OpenKey(registry.CURRENT_USER, approvedKey, registry.SET_VALUE)
	if err != nil {
		return nil
	}
	defer k.Close()
	_ = k.DeleteValue(AppName)
	return nil
}

func filetimeNow() uint64 {
	// Windows FILETIME: 100-ns intervals since 1601-01-01 UTC.
	const epochDiff = 116444736000000000
	ns := time.Now().UTC().UnixNano()
	return uint64(ns/100) + epochDiff
}

func ensureTask(exePath string) error {
	tr := fmt.Sprintf(`"%s" /autostart`, exePath)
	cmd := exec.Command("schtasks", "/Create",
		"/TN", taskName,
		"/TR", tr,
		"/SC", "ONLOGON",
		"/RL", "LIMITED",
		"/F",
	)
	cmd.SysProcAttr = hiddenSysProc()
	out, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("%w: %s", err, strings.TrimSpace(string(out)))
	}
	return nil
}

func deleteTask() error {
	cmd := exec.Command("schtasks", "/Delete", "/TN", taskName, "/F")
	cmd.SysProcAttr = hiddenSysProc()
	_ = cmd.Run()
	return nil
}

func taskExists() bool {
	cmd := exec.Command("schtasks", "/Query", "/TN", taskName)
	cmd.SysProcAttr = hiddenSysProc()
	return cmd.Run() == nil
}

func unquote(s string) string {
	s = strings.TrimSpace(s)
	if len(s) >= 2 && s[0] == '"' {
		if i := strings.Index(s[1:], `"`); i >= 0 {
			return s[1 : i+1]
		}
	}
	// Path may be followed by args: "C:\...\exe" /autostart
	fields := strings.Fields(s)
	if len(fields) > 0 {
		return strings.Trim(fields[0], `"`)
	}
	return s
}
