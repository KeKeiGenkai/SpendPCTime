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
	if pathLooksLikeNoise(exePathOrName) {
		return true
	}
	return false
}

func pathLooksLikeNoise(exePath string) bool {
	p := strings.ToLower(strings.ReplaceAll(exePath, "/", `\`))
	for _, frag := range autoHidePathFrags {
		if strings.Contains(p, frag) {
			return true
		}
	}
	return false
}

// HardIgnore means: never upsert / never track (not even under Hidden).
func HardIgnore(exePathOrName string) bool {
	name := strings.ToLower(filepath.Base(exePathOrName))
	if name == "" {
		return true
	}
	if _, ok := hardIgnoreExact[name]; ok {
		return true
	}
	for _, p := range hardIgnoreContains {
		if strings.Contains(name, p) {
			return true
		}
	}
	p := strings.ToLower(strings.ReplaceAll(exePathOrName, "/", `\`))
	for _, frag := range hardIgnorePathFrags {
		if strings.Contains(p, frag) {
			return true
		}
	}
	return false
}

var hardIgnoreExact = map[string]struct{}{
	// OS / session
	"system": {}, "registry": {}, "idle": {}, "memory compression": {},
	"smss.exe": {}, "csrss.exe": {}, "wininit.exe": {}, "services.exe": {},
	"lsass.exe": {}, "svchost.exe": {}, "fontdrvhost.exe": {}, "dwm.exe": {},
	"conhost.exe": {}, "sihost.exe": {}, "taskhostw.exe": {}, "runtimebroker.exe": {},
	"searchhost.exe": {}, "startmenuexperiencehost.exe": {}, "shellexperiencehost.exe": {},
	"applicationframehost.exe": {}, "systemsettings.exe": {}, "systemsettingsbroker.exe": {},
	"securityhealthservice.exe": {}, "securityhealthsystray.exe": {},
	"textinputhost.exe": {}, "tabtip.exe": {}, "ctfmon.exe": {}, "dllhost.exe": {},
	"wmiprvse.exe": {}, "wudfhost.exe": {}, "taskmgr.exe": {},
	"explorer.exe": {}, // shell — not a tracked "app session"
	// Shells / terminals as noise from toolchains
	"cmd.exe": {}, "powershell.exe": {}, "pwsh.exe": {}, "openconsole.exe": {},
	"windowsterminal.exe": {}, "wt.exe": {},
	// Toolchain CLIs (real apps are their own .exe — e.g. Minecraft is javaw with a window)
	"go.exe": {}, "gofmt.exe": {}, "dlv.exe": {},
	"git.exe": {}, "git-remote-https.exe": {}, "git-lfs.exe": {},
	"curl.exe": {}, "wget.exe": {}, "ssh.exe": {}, "scp.exe": {},
	"bash.exe": {}, "sh.exe": {}, "mintty.exe": {},
	"npm.exe": {}, "npx.exe": {}, "yarn.exe": {},
	"rustc.exe": {}, "cargo.exe": {}, "rustup.exe": {},
	"msbuild.exe": {}, "csc.exe": {}, "vbcscompiler.exe": {},
	// Remote desktop helpers (the remote session apps still have their own windows)
	"rdpclip.exe": {}, "rdpinit.exe": {}, "rdpshell.exe": {}, "tscon.exe": {},
}

var hardIgnoreContains = []string{
	"crashpad", "crashreporter", "gpu-process", "utility-process",
	"renderer", "broker.exe",
}

var hardIgnorePathFrags = []string{
	`\windows\system32\`,
	`\windows\syswow64\`,
	`\windows\winsxs\`,
	`\go\pkg\tool\`,
	`\go\bin\`,
}

var autoHideExact = map[string]struct{}{
	"gamingservices.exe": {}, "gamingservicesnet.exe": {},
	"rtkauduservice64.exe": {}, "rtkauduservice.exe": {},
	"audiodg.exe": {}, "sppsvc.exe": {}, "winws.exe": {},
	"searchindexer.exe": {}, "searchprotocolhost.exe": {}, "searchfilterhost.exe": {},
	"useroobebroker.exe": {}, "useroobebroker": {},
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
	"wanotify.exe": {},
	"fxssvc.exe":   {}, "printisolationhost.exe": {},
	"prevhost.exe": {}, "thumbnailextractionhost.exe": {},
	"chxsmartscreen.exe": {}, "mpcmdrun.exe": {}, "nissrv.exe": {},
	"mssense.exe": {}, "senseir.exe": {}, "sensesampleuploader.exe": {},
	"appidcertstorecheck.exe": {}, "winrtutil64.exe": {}, "winrtutil.exe": {},
	"screenclippinghost.exe": {}, "pickerhost.exe": {},
	"updater.exe": {}, "update.exe": {}, "installagent.exe": {},
	"wallpaper32.exe": {}, "wallpaper64.exe": {}, "wallpaperservice32.exe": {},
	"adobe notification client.exe": {}, "armsvc.exe": {},
	"onedrive.exe": {}, "onedrivestandaloneupdater.exe": {},
	"microsoftedgeupdate.exe": {}, "googleupdate.exe": {}, "googlecrashhandler.exe": {},
	"googlecrashhandler64.exe": {},
	"steamservice.exe":         {}, "steamerrorreporter.exe": {},
	"code - helper.exe": {}, "codehelper.exe": {},
	"fsnotifier.exe": {}, "fsnotifier64.exe": {},
	"jb_helper.exe": {}, "jcef_helper.exe": {},
}

var autoHideContains = []string{
	"telemetry", "crashpad", "crashreporter", "webview2",
	"gpu-process", "utility-process", ".test.exe", "_test.exe",
	"helper.exe", "helper-bin", "updatehelper", "installer",
}

var autoHidePathFrags = []string{
	`\appdata\local\temp\`,
	`\appdata\local\microsoft\edgeupdate\`,
	`\appdata\local\google\update\`,
	`\jetbrains\`, // jbr helpers etc. — real IDEs are neverHide by exe name
}

var neverHide = map[string]struct{}{
	"discord.exe": {}, "chrome.exe": {}, "msedge.exe": {}, "firefox.exe": {},
	"brave.exe": {}, "opera.exe": {},
	"code.exe": {}, "cursor.exe": {}, "devenv.exe": {},
	"idea64.exe": {}, "pycharm64.exe": {}, "webstorm64.exe": {}, "goland64.exe": {},
	"clion64.exe": {}, "rider64.exe": {}, "phpstorm64.exe": {},
	"steam.exe": {}, "steamwebhelper.exe": {}, "epicgameslauncher.exe": {},
	"telegram.exe": {}, "spotify.exe": {}, "obs64.exe": {}, "obs.exe": {},
	"vlc.exe": {}, "notepad.exe": {}, "notepad++.exe": {},
	"spendpctime.exe": {},
	"dota2.exe":       {}, "cs2.exe": {}, "valorant.exe": {},
	"mstsc.exe": {}, "msrdc.exe": {},
}

// NeverAutoHide overrides contains/path matching for well-known user apps.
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
	if HardIgnore(exePathOrName) {
		return true
	}
	name := strings.ToLower(filepath.Base(exePathOrName))
	if strings.HasSuffix(name, ".test.exe") || strings.HasSuffix(name, "_test.exe") {
		return true
	}
	return AutoHide(exePathOrName)
}
