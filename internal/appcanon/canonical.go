package appcanon

import (
	"path/filepath"
	"regexp"
	"strings"
)

var (
	suffixRe = regexp.MustCompile(`(?i)(64|32|_x64|_x86|-x64|-x86|\.x64|\.x86|_amd64|_win64|_win32)$`)
	multiRe  = regexp.MustCompile(`(?i)(64|32)$`)
)

// Key builds a stable identity for related executables in the same folder
// (e.g. game.exe and game64.exe → same key).
func Key(exePath string) string {
	clean := filepath.Clean(exePath)
	dir := strings.ToLower(filepath.Dir(clean))
	base := strings.ToLower(filepath.Base(clean))
	base = strings.TrimSuffix(base, ".exe")
	base = normalizeBase(base)
	if dir == "." {
		dir = ""
	}
	return dir + "|" + base
}

func normalizeBase(base string) string {
	prev := ""
	for base != prev {
		prev = base
		base = suffixRe.ReplaceAllString(base, "")
		base = strings.Trim(base, "_-.")
	}
	// game64 → game after loop; also handle trailing digits-only leftovers carefully
	if multiRe.MatchString(base) && len(base) > 2 {
		base = multiRe.ReplaceAllString(base, "")
	}
	return base
}

// DisplayStem is a human-friendly name from exe without 64/32 suffixes.
func DisplayStem(exePathOrName string) string {
	base := filepath.Base(exePathOrName)
	base = strings.TrimSuffix(base, filepath.Ext(base))
	stem := normalizeBase(strings.ToLower(base))
	if stem == "" {
		return base
	}
	// Keep original casing roughly: use stem if original lower matches pattern
	return stem
}
