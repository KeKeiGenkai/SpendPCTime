package install

import (
	"io"
	"os"
	"path/filepath"

	"SpendPCTime/internal/appdata"
)

// EnsureCanonicalExe copies currentExe into %LOCALAPPDATA%\SpendPCTime\SpendPCTime.exe
// when missing or older/different size. Returns the stable path to register for autostart.
func EnsureCanonicalExe(currentExe string) (string, error) {
	dest, err := appdata.InstalledExePath()
	if err != nil {
		return "", err
	}
	currentExe, err = filepath.Abs(currentExe)
	if err != nil {
		return "", err
	}
	if sameFile(currentExe, dest) {
		return dest, nil
	}
	if needsCopy(currentExe, dest) {
		if err := copyFile(currentExe, dest); err != nil {
			return "", err
		}
		appdata.AppendStartupLog("install: copied exe to %s", dest)
	}
	return dest, nil
}

func sameFile(a, b string) bool {
	aa, err1 := filepath.Abs(a)
	bb, err2 := filepath.Abs(b)
	if err1 != nil || err2 != nil {
		return false
	}
	return filepath.Clean(aa) == filepath.Clean(bb)
}

func needsCopy(src, dst string) bool {
	si, err := os.Stat(src)
	if err != nil {
		return false
	}
	di, err := os.Stat(dst)
	if err != nil {
		return true
	}
	if si.Size() != di.Size() {
		return true
	}
	return si.ModTime().After(di.ModTime())
}

func copyFile(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return err
	}
	tmp := dst + ".tmp"
	out, err := os.OpenFile(tmp, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o755)
	if err != nil {
		return err
	}
	_, copyErr := io.Copy(out, in)
	closeErr := out.Close()
	if copyErr != nil {
		_ = os.Remove(tmp)
		return copyErr
	}
	if closeErr != nil {
		_ = os.Remove(tmp)
		return closeErr
	}
	_ = os.Remove(dst)
	return os.Rename(tmp, dst)
}
