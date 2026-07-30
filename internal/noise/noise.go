package noise

import (
	"path/filepath"
	"strings"
)

// AutoHide reports whether an executable should be hidden from main UI by default
// (still tracked and visible under "Hidden").
func AutoHide(exePathOrName string) bool {
	name := strings.ToLower(filepath.Base(exePathOrName))
	if name == "" {
		return false
	}
	if _, ok := autoHideExact[name]; ok {
		return true
	}
	for _, p := range autoHideContains {
		if strings.Contains(name, p) {
			return true
		}
	}
	return false
}

var autoHideExact = map[string]struct{}{
	"gamingservices.exe": {}, "gamingservicesnet.exe": {},
	"rtkauduservice64.exe": {}, "rtkauduservice.exe": {},
	"audiodg.exe": {}, "sppsvc.exe": {}, "winws.exe": {},
	"searchindexer.exe": {}, "searchprotocolhost.exe": {}, "searchfilterhost.exe": {},
	"useroobebroker.exe": {}, "useroobebroker": {},
	"textinputhost.exe": {}, "tabtip.exe": {},
	"ctfmon.exe": {}, "dllhost.exe": {}, "wmiprvse.exe": {},
	"msiexec.exe": {}, "trustedinstaller.exe": {},
	"compattelrunner.exe": {}, "compattelemetryrunner.exe": {},
	"mousocoreworker.exe": {}, "tiworker.exe": {}, "trustedinstaller": {},
	"backgroundtaskhost.exe": {}, "backgroundtransferhost.exe": {},
	"smartscreen.exe": {}, "securityhealthhost.exe": {},
	"widgetservice.exe": {}, "widgets.exe": {},
	"phoneexperiencehost.exe": {}, "yourphone.exe": {},
	"crossdeviceresume.exe": {}, "crossdeviceservice.exe": {},
	"lockapp.exe": {}, "logonui.exe": {},
	"nvcontainer.exe": {}, "nvdisplay.container.exe": {}, "nvidia share.exe": {},
	"amddvr.exe": {}, "amdow.exe": {}, "amdrsserv.exe": {},
	"radeonsoftware.exe": {}, "cncmd.exe": {},
	"igfxem.exe": {}, "igfxcuiservice.exe": {},
	"jhi_service.exe": {}, "lms.exe": {},
	"wmpnetwk.exe": {}, "wmiapsrv.exe": {},
	"aggregatorhost.exe": {}, "passthroughsvc.exe": {},
	"gamebarpresencewriter.exe": {}, "gamebar.exe": {}, "gamingserver.exe": {},
	"nvbackend.exe": {}, "nvtelemetrycontainer.exe": {},
	"officeclicktorun.exe": {}, "appvshnotify.exe": {},
	"sedsvc.exe": {}, "diagtrackrunner.exe": {},
	"wanotify.exe": {}, "wudfhost.exe": {},
	"fxssvc.exe": {}, "printisolationhost.exe": {},
	"prevhost.exe": {}, "thumbnailextractionhost.exe": {},
	"shellexperiencehost.exe": {}, "startmenuexperiencehost.exe": {},
	"applicationframehost.exe": {}, "systemsettingsbroker.exe": {},
	"runtimebroker.exe": {}, "taskhostw.exe": {},
	"sihost.exe": {}, "fontdrvhost.exe": {}, "conhost.exe": {},
	"dwm.exe": {}, "csrss.exe": {}, "smss.exe": {},
	"wininit.exe": {}, "services.exe": {}, "lsass.exe": {}, "svchost.exe": {},
	"registry": {}, "system": {}, "idle": {}, "memory compression": {},
	"securityhealthservice.exe": {}, "securityhealthsystray.exe": {},
	"chxsmartscreen.exe": {}, "mpcmdrun.exe": {}, "nissrv.exe": {},
	"mssense.exe": {}, "senseir.exe": {}, "sensesampleuploader.exe": {},
	"appidcertstorecheck.exe": {}, "winrtutil64.exe": {}, "winrtutil.exe": {},
	"screenclippinghost.exe": {}, "pickerhost.exe": {},
	"updater.exe": {}, "update.exe": {}, "installagent.exe": {},
	"go.exe": {}, "git.exe": {}, "curl.exe": {},
}

var autoHideContains = []string{
	"telemetry", "crashpad", "crashreporter", "webview2",
	"gpu-process", "utility-process", ".test.exe", "_test.exe",
}

var neverHide = map[string]struct{}{
	"discord.exe": {}, "chrome.exe": {}, "msedge.exe": {}, "firefox.exe": {},
	"code.exe": {}, "devenv.exe": {}, "idea64.exe": {}, "pycharm64.exe": {},
	"steam.exe": {}, "steamwebhelper.exe": {}, "epicgameslauncher.exe": {},
	"telegram.exe": {}, "spotify.exe": {}, "obs64.exe": {}, "obs.exe": {},
	"vlc.exe": {}, "notepad.exe": {}, "notepad++.exe": {}, "explorer.exe": {},
	"windowsterminal.exe": {}, "powershell.exe": {}, "pwsh.exe": {}, "cmd.exe": {},
	"spendpctime.exe": {},
}

// NeverAutoHide overrides contains-matching for well-known user apps.
func NeverAutoHide(exePathOrName string) bool {
	name := strings.ToLower(filepath.Base(exePathOrName))
	_, ok := neverHide[name]
	return ok
}

// ShouldAutoHide is AutoHide with NeverAutoHide override.
func ShouldAutoHide(exePathOrName string) bool {
	if NeverAutoHide(exePathOrName) {
		return false
	}
	name := strings.ToLower(filepath.Base(exePathOrName))
	if strings.HasSuffix(name, ".test.exe") || strings.HasSuffix(name, "_test.exe") {
		return true
	}
	return AutoHide(exePathOrName)
}
