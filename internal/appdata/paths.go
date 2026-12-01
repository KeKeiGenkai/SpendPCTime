package appdata

import (
	"fmt"
	"os"
	"path/filepath"
	"time"
)

const AppName = "SpendPCTime"

func Dir() (string, error) {
	base, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	dir := filepath.Join(base, AppName)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	return dir, nil
}

func DBPath() (string, error) {
	dir, err := Dir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "spendpctime.db"), nil
}

// LocalDir is a stable install location for the exe used by autostart (%LOCALAPPDATA%).
func LocalDir() (string, error) {
	base, err := os.UserCacheDir()
	if err != nil {
		base, err = os.UserConfigDir()
		if err != nil {
			return "", err
		}
	}
	// Prefer LOCALAPPDATA on Windows via UserCacheDir; fall back to config.
	dir := filepath.Join(base, AppName)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	return dir, nil
}

func InstalledExePath() (string, error) {
	dir, err := LocalDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, AppName+".exe"), nil
}

func StartupLogPath() (string, error) {
	dir, err := Dir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "startup.log"), nil
}

// AppendStartupLog writes a line to startup.log (best-effort).
func AppendStartupLog(format string, args ...any) {
	path, err := StartupLogPath()
	if err != nil {
		return
	}
	f, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		return
	}
	defer f.Close()
	_, _ = fmt.Fprintf(f, "%s %s\n", time.Now().Format(time.RFC3339), fmt.Sprintf(format, args...))
}
