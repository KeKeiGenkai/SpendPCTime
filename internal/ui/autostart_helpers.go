package ui

import (
	"SpendPCTime/internal/appdata"
	"SpendPCTime/internal/autostart"
	"SpendPCTime/internal/i18n"
	"SpendPCTime/internal/install"
)

func (ui *AppUI) syncAutostart(wanted bool) autostart.Status {
	src := ui.exePath
	canonical, err := install.EnsureCanonicalExe(src)
	if err != nil {
		appdata.AppendStartupLog("install failed: %v", err)
		canonical = src
	} else {
		ui.canonicalExe = canonical
	}
	st, err := autostart.Heal(wanted, canonical)
	if err != nil {
		appdata.AppendStartupLog("heal failed: %v", err)
	}
	ui.autostartStatus = st
	return st
}

func (ui *AppUI) refreshAutostartStatus() autostart.Status {
	path := ui.canonicalExe
	if path == "" {
		path = ui.exePath
	}
	st := autostart.Probe(ui.settings.Autostart, path)
	ui.autostartStatus = st
	return st
}

func autostartStatusText(st autostart.Status) string {
	switch st.Message {
	case "ok":
		return i18n.T("autostartOK")
	case "disabled_by_windows":
		return i18n.T("autostartDisabled")
	case "missing_exe":
		return i18n.T("autostartMissing")
	case "not_registered", "broken":
		return i18n.T("autostartBroken")
	default:
		if !st.Wanted {
			return ""
		}
		return i18n.T("autostartBroken")
	}
}
