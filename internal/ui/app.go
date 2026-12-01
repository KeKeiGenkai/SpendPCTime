package ui

import (
	"context"
	"fmt"
	"image/color"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"SpendPCTime/internal/assets"
	"SpendPCTime/internal/autostart"
	"SpendPCTime/internal/collector"
	"SpendPCTime/internal/i18n"
	"SpendPCTime/internal/icon"
	"SpendPCTime/internal/idle"
	"SpendPCTime/internal/store"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

type AppUI struct {
	fyneApp   fyne.App
	win       fyne.Window
	store     store.Store
	collector *collector.Collector
	ctx       context.Context
	cancel    context.CancelFunc
	exePath   string
	canonicalExe string
	settings  store.Settings
	autostartStatus autostart.Status
	content   *fyne.Container
	page      string
	day       string
	// Visible window on the day timeline (minutes from 00:00). End=0 means unset/full day.
	timelineViewStart float64
	timelineViewEnd   float64
	todaySplitOffset  float64
	todaySplit        *container.Split
	todayDetailsOpen  bool
	timelineBoard     *timelineWidget
	navHost           *fyne.Container
	overlaysMu        sync.Mutex
	overlays          map[int64]fyne.Window
	startHidden       bool
}

func Run(fyneApp fyne.App, st store.Store, exePath string, startHidden bool) {
	ctx, cancel := context.WithCancel(context.Background())
	ui := &AppUI{
		fyneApp:           fyneApp,
		store:             st,
		ctx:               ctx,
		cancel:            cancel,
		exePath:           exePath,
		page:              "today",
		day:               todayString(),
		timelineViewStart: 0,
		timelineViewEnd:   24 * 60,
		todaySplitOffset:  0.72,
		overlays:          map[int64]fyne.Window{},
		startHidden:       startHidden,
	}

	settings, err := st.GetSettings(ctx)
	if err != nil {
		settings = store.DefaultSettings()
	}
	ui.settings = settings
	i18n.Set(settings.Language)
	ui.applyTheme(settings.Theme)

	ui.win = fyneApp.NewWindow(i18n.T("brand"))
	ui.win.SetIcon(assets.IconForTheme(ui.themeDark()))
	ui.win.Resize(fyne.NewSize(1100, 720))
	ui.win.SetFixedSize(false)
	ui.win.SetMaster()
	ui.win.SetCloseIntercept(func() {
		ui.win.Hide()
	})

	mon := idle.New()
	ui.collector = collector.New(st, mon, exePath)
	ui.collector.OnOverlay = func(info store.OverlayInfo) {
		fyne.Do(func() { ui.showOverlay(info) })
	}
	ui.collector.OnOverlayDismiss = func(appID int64) {
		fyne.Do(func() { ui.dismissOverlay(appID) })
	}
	ui.collector.OnNotePrompt = func(prompt store.NotePrompt) {
		fyne.Do(func() {
			ui.dismissOverlay(prompt.AppID)
			ui.showNoteDialog(prompt.AppID, prompt.DisplayName, &prompt.SessionID, prompt.Day)
		})
	}
	go ui.collector.Run(ctx)

	ui.syncAutostart(settings.Autostart)

	ui.setupTray()
	ui.buildShell()
	ui.bindTimelineKeys()
	ui.startTodayAutoRefresh()

	if !settings.OnboardingDone {
		ui.showOnboarding()
	} else {
		ui.showPage("today")
		if startHidden {
			ui.win.Hide()
		} else {
			ui.win.Show()
			applyNativeWindowChrome(i18n.T("brand"), ui.themeDark())
		}
	}

	ui.win.ShowAndRun()
	cancel()
	_ = st.Close()
}

func (ui *AppUI) startTodayAutoRefresh() {
	go func() {
		t := time.NewTicker(5 * time.Minute)
		defer t.Stop()
		for {
			select {
			case <-ui.ctx.Done():
				return
			case <-t.C:
				fyne.Do(func() {
					if ui.page == "today" && ui.day == todayString() {
						ui.showPage("today")
					}
				})
			}
		}
	}()
}

func (ui *AppUI) bindTimelineKeys() {
	c := ui.win.Canvas()
	bind := func(key fyne.KeyName, fn func(*timelineWidget)) {
		c.AddShortcut(&desktop.CustomShortcut{KeyName: key}, func(fyne.Shortcut) {
			if ui.page != "today" || ui.timelineBoard == nil {
				return
			}
			fn(ui.timelineBoard)
		})
	}
	bind(fyne.KeyLeft, func(b *timelineWidget) { b.pan(-b.viewSpan() * 0.2) })
	bind(fyne.KeyRight, func(b *timelineWidget) { b.pan(b.viewSpan() * 0.2) })
	bind(fyne.KeyUp, func(b *timelineWidget) { b.zoomIn() })
	bind(fyne.KeyDown, func(b *timelineWidget) { b.zoomOut() })
	bind(fyne.KeyHome, func(b *timelineWidget) { b.resetZoom() })
}

func (ui *AppUI) setupTray() {
	desk, ok := ui.fyneApp.(desktop.App)
	if !ok {
		return
	}
	desk.SetSystemTrayIcon(assets.IconForTheme(ui.themeDark()))
	desk.SetSystemTrayMenu(fyne.NewMenu(i18n.T("brand"),
		fyne.NewMenuItem(i18n.T("open"), func() {
			ui.win.Show()
			ui.win.RequestFocus()
		}),
		fyne.NewMenuItemSeparator(),
		fyne.NewMenuItem(i18n.T("quit"), func() {
			ui.cancel()
			ui.fyneApp.Quit()
		}),
	))
}

func (ui *AppUI) applyTheme(name string) {
	dark := false
	switch name {
	case "dark":
		dark = true
	case "light":
		dark = false
	default:
		dark = ui.fyneApp.Settings().ThemeVariant() == theme.VariantDark
	}
	ui.fyneApp.Settings().SetTheme(newNotionTheme(dark))
	ico := assets.IconForTheme(dark)
	ui.fyneApp.SetIcon(ico)
	if ui.win != nil {
		ui.win.SetIcon(ico)
		applyNativeWindowChrome(i18n.T("brand"), dark)
	}
	ui.setupTray()
}

func (ui *AppUI) buildShell() {
	dark := ui.themeDark()
	brandIcon := widget.NewIcon(assets.IconForTheme(dark))
	brand := widget.NewLabelWithStyle(i18n.T("brand"), fyne.TextAlignLeading, fyne.TextStyle{Bold: true})
	brandRow := container.NewHBox(brandIcon, brand)
	tag := captionLabel(i18n.T("tagline"))

	ui.navHost = container.NewVBox()
	ui.rebuildNav()

	navCol := container.NewBorder(
		container.NewVBox(brandRow, tag, hairline(dark)),
		nil, nil, nil,
		container.NewPadded(ui.navHost),
	)

	sideBG := canvas.NewRectangle(sidebarFill(dark))
	sideBG.SetMinSize(fyne.NewSize(176, 1))
	sidebar := container.NewStack(sideBG, container.New(layout.NewCustomPaddedLayout(12, 12, 10, 10), navCol))

	ui.content = container.NewStack()
	main := container.New(layout.NewCustomPaddedLayout(12, 16, 16, 16), ui.content)
	ui.win.SetContent(container.NewBorder(nil, nil, container.NewHBox(sidebar, hairline(dark)), nil, main))
	applyNativeWindowChrome(i18n.T("brand"), dark)
}

func (ui *AppUI) rebuildNav() {
	if ui.navHost == nil {
		return
	}
	dark := ui.themeDark()
	page := ui.page
	if page == "" {
		page = "today"
	}
	ui.navHost.Objects = []fyne.CanvasObject{
		navRow(i18n.T("today"), page == "today", dark, func() { ui.showPage("today") }),
		navRow(i18n.T("apps"), page == "apps", dark, func() { ui.showPage("apps") }),
		navRow(i18n.T("settings"), page == "settings", dark, func() { ui.showPage("settings") }),
	}
	ui.navHost.Refresh()
}

func (ui *AppUI) refreshNavLabels() {
	ui.rebuildNav()
	ui.win.SetTitle(i18n.T("brand"))
	ui.setupTray()
}

func (ui *AppUI) markNav(page string) {
	ui.page = page
	ui.rebuildNav()
}

func (ui *AppUI) showPage(page string) {
	if ui.todaySplit != nil {
		ui.todaySplitOffset = ui.todaySplit.Offset
	}
	ui.page = page
	ui.markNav(page)
	var content fyne.CanvasObject
	switch page {
	case "apps":
		visible, err := ui.store.ListApps(ui.ctx, store.ListAppsOpts{})
		if err != nil {
			visible = nil
		}
		hidden, err := ui.store.ListApps(ui.ctx, store.ListAppsOpts{OnlyHidden: true})
		if err != nil {
			hidden = nil
		}
		content = ui.renderAppsPage(visible, hidden)
	case "settings":
		templates, err := ui.store.ListTemplates(ui.ctx)
		if err != nil {
			templates = nil
		}
		content = ui.renderSettingsPage(ui.settings, templates)
	default:
		stats, err := ui.store.GetDayStats(ui.ctx, ui.day)
		if err != nil {
			stats = store.DayStats{Day: ui.day, Hours: make([]store.HourBucket, 24)}
		}
		content = ui.renderTodayPage(stats)
	}

	ui.content.Objects = []fyne.CanvasObject{content}
	ui.content.Refresh()
}

func (ui *AppUI) renderTodayPage(stats store.DayStats) fyne.CanvasObject {
	days, err := ui.store.ListDaysWithUsage(ui.ctx)
	if err != nil {
		days = nil
	}
	dark := ui.themeDark()

	detailsHost := container.NewVBox()
	rebuildDetails := func() {
		if ui.todayDetailsOpen {
			detailsHost.Objects = []fyne.CanvasObject{
				ui.buildDayMetrics(stats),
				ui.buildWeekStrip(ui.day),
			}
		} else {
			detailsHost.Objects = nil
		}
		detailsHost.Refresh()
	}

	toggleLbl := i18n.T("dayDetailsShow")
	if ui.todayDetailsOpen {
		toggleLbl = i18n.T("dayDetailsHide")
	}
	toggle := toolButton(toggleLbl, func() {
		ui.todayDetailsOpen = !ui.todayDetailsOpen
		ui.showPage("today")
	})

	nav := ui.buildDayNavBar(days)
	header := container.NewVBox(
		container.NewBorder(nil, nil, nil, toggle, nav),
		detailsHost,
	)
	rebuildDetails()

	timeline := ui.buildPackedTimeline(stats)
	list := ui.buildTodayAppsList(stats.Apps)
	split := container.NewVSplit(timeline, list)
	off := ui.todaySplitOffset
	if off <= 0.05 || off >= 0.95 {
		off = 0.72
	}
	split.SetOffset(off)
	ui.todaySplit = split
	page := container.NewBorder(
		container.NewVBox(header, hairline(dark)),
		nil, nil, nil, split,
	)
	if ui.timelineBoard != nil {
		fyne.Do(func() {
			ui.win.Canvas().Focus(ui.timelineBoard)
		})
	}
	return page
}

type uiTimelineSeg struct {
	appID       int64
	displayName string
	startMin    float64
	endMin      float64
	color       color.NRGBA
	idleRatio   float64
	activeSecs  int64
	idleSecs    int64
}

func (ui *AppUI) buildTodayAppsList(apps []store.AppDayStat) fyne.CanvasObject {
	running := map[int64]bool{}
	if ui.collector != nil {
		running = ui.collector.RunningAppIDs()
	}
	list := widget.NewList(
		func() int {
			if len(apps) == 0 {
				return 1
			}
			return len(apps)
		},
		func() fyne.CanvasObject {
			ico := widget.NewIcon(theme.FileApplicationIcon())
			live := widget.NewLabel("")
			live.Importance = widget.HighImportance
			name := widget.NewLabel("name")
			meta := widget.NewLabel("meta")
			btn := widget.NewButton(i18n.T("saveNote"), nil)
			titleRow := container.NewHBox(live, name)
			body := container.NewBorder(nil, nil, ico, nil, container.NewVBox(titleRow, meta))
			wrap := newSecondaryWrap(body, nil)
			return container.NewBorder(nil, nil, nil, btn, wrap)
		},
		func(id widget.ListItemID, obj fyne.CanvasObject) {
			row := obj.(*fyne.Container)
			btn, wrapObj := borderRightAndCenter(row)
			wrap := wrapObj.(*secondaryWrap)
			body := wrap.content.(*fyne.Container)
			ico, texts := borderIconAndTexts(body)
			titleRow := texts.Objects[0].(*fyne.Container)
			live := titleRow.Objects[0].(*widget.Label)
			name := titleRow.Objects[1].(*widget.Label)
			meta := texts.Objects[1].(*widget.Label)
			if len(apps) == 0 {
				name.SetText(i18n.T("noData"))
				meta.SetText(i18n.T("trackingBg"))
				live.SetText("")
				btn.Hide()
				wrap.onSecondary = nil
				return
			}
			btn.Show()
			a := apps[id]
			name.SetText(a.DisplayName)
			if running[a.AppID] {
				live.SetText("● " + i18n.T("running"))
			} else {
				live.SetText("")
			}
			meta.SetText(i18n.T("active") + ": " + fmtDuration(a.ActiveSeconds) + " · " + i18n.T("idle") + ": " + fmtDuration(a.IdleSeconds) + " · " + i18n.T("total") + ": " + fmtDuration(a.ActiveSeconds+a.IdleSeconds))
			if a.LastNote != nil {
				meta.SetText(meta.Text + " · " + fmtNote(a.LastNote))
			}
			if res := icon.ResourceForExe(a.ExePath); res != nil {
				ico.SetResource(res)
			} else {
				ico.SetResource(theme.FileApplicationIcon())
			}
			appID := a.AppID
			display := a.DisplayName
			btn.OnTapped = func() {
				ui.showNoteDialog(appID, display, nil, ui.day)
			}
			wrap.onSecondary = func(e *fyne.PointEvent) {
				ui.showAppContextMenu(appID, display, false, e.AbsolutePosition)
			}
		},
	)
	return list
}

func appTrackColor(appID int64) color.NRGBA {
	palette := []color.NRGBA{
		{R: 0x4A, G: 0x6F, B: 0xA5, A: 0xFF}, // steel
		{R: 0x6B, G: 0x7F, B: 0xA3, A: 0xFF}, // slate
		{R: 0xC4, G: 0x7A, B: 0x3A, A: 0xFF}, // amber
		{R: 0x5C, G: 0x8A, B: 0x6E, A: 0xFF}, // sage
		{R: 0xB5, G: 0x5D, B: 0x6A, A: 0xFF}, // rose
		{R: 0x5A, G: 0x8A, B: 0x9E, A: 0xFF}, // ocean gray
	}
	if appID < 0 {
		appID = -appID
	}
	return palette[int(appID)%len(palette)]
}

func packTimelineLanes(segments []uiTimelineSeg) [][]uiTimelineSeg {
	if len(segments) == 0 {
		return nil
	}
	// Keep every segment of the same app on one lane; fill free gaps with other apps.
	byApp := map[int64][]uiTimelineSeg{}
	order := make([]int64, 0)
	seen := map[int64]bool{}
	for _, seg := range segments {
		byApp[seg.appID] = append(byApp[seg.appID], seg)
		if !seen[seg.appID] {
			seen[seg.appID] = true
			order = append(order, seg.appID)
		}
	}
	for id := range byApp {
		sort.Slice(byApp[id], func(i, j int) bool { return byApp[id][i].startMin < byApp[id][j].startMin })
	}
	// Prefer apps with more total wall time / more sessions first so anchors claim lanes early.
	sort.SliceStable(order, func(i, j int) bool {
		ai, aj := byApp[order[i]], byApp[order[j]]
		if len(ai) != len(aj) {
			return len(ai) > len(aj)
		}
		var ti, tj float64
		for _, s := range ai {
			ti += s.endMin - s.startMin
		}
		for _, s := range aj {
			tj += s.endMin - s.startMin
		}
		if ti != tj {
			return ti > tj
		}
		return ai[0].startMin < aj[0].startMin
	})

	lanes := make([][]uiTimelineSeg, 0, len(order))
	for _, appID := range order {
		bundle := byApp[appID]
		placed := false
		for i := range lanes {
			if bundleFitsLane(lanes[i], bundle) {
				lanes[i] = append(lanes[i], bundle...)
				sort.Slice(lanes[i], func(a, b int) bool { return lanes[i][a].startMin < lanes[i][b].startMin })
				placed = true
				break
			}
		}
		if !placed {
			cp := append([]uiTimelineSeg{}, bundle...)
			lanes = append(lanes, cp)
		}
	}
	return lanes
}

func bundleFitsLane(lane, bundle []uiTimelineSeg) bool {
	for _, cand := range bundle {
		for _, existing := range lane {
			if rangesOverlap(cand.startMin, cand.endMin, existing.startMin, existing.endMin) {
				return false
			}
		}
	}
	return true
}

func rangesOverlap(a0, a1, b0, b1 float64) bool {
	return a0 < b1 && b0 < a1
}

func idleRatioForRange(hours []store.HourBucket, startMin, endMin float64) float64 {
	if endMin <= startMin {
		return 0
	}
	if len(hours) < 24 {
		return 0
	}
	var idleSec float64
	rangeSec := (endMin - startMin) * 60
	if rangeSec <= 0 {
		return 0
	}
	for h := 0; h < 24; h++ {
		hStart := float64(h * 60)
		hEnd := float64((h + 1) * 60)
		overlap := minF(endMin, hEnd) - maxF(startMin, hStart)
		if overlap <= 0 {
			continue
		}
		total := float64(hours[h].ActiveSeconds + hours[h].IdleSeconds)
		if total <= 0 {
			continue
		}
		idlePart := float64(hours[h].IdleSeconds) / total
		idleSec += overlap * 60 * idlePart
	}
	return clampF(idleSec/rangeSec, 0, 1)
}

func blendWithWhite(c color.NRGBA, factor float64) color.NRGBA {
	return blendToward(c, color.NRGBA{R: 0xFF, G: 0xFF, B: 0xFF, A: 0xFF}, factor)
}

func blendToward(c, toward color.NRGBA, factor float64) color.NRGBA {
	factor = clampF(factor, 0, 1)
	mix := func(a, b uint8) uint8 {
		return uint8(float64(a)*(1-factor) + float64(b)*factor)
	}
	return color.NRGBA{R: mix(c.R, toward.R), G: mix(c.G, toward.G), B: mix(c.B, toward.B), A: 220}
}

func (ui *AppUI) idleBlend(c color.NRGBA) color.NRGBA {
	if ui.themeDark() {
		return blendToward(c, color.NRGBA{R: 0x1C, G: 0x20, B: 0x26, A: 0xFF}, 0.55)
	}
	return blendToward(c, color.NRGBA{R: 0xFF, G: 0xFF, B: 0xFF, A: 0xFF}, 0.72)
}

func clampF(v, lo, hi float64) float64 {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

func minF(a, b float64) float64 {
	if a < b {
		return a
	}
	return b
}

func maxF(a, b float64) float64 {
	if a > b {
		return a
	}
	return b
}

func mergeSegmentsByApp(in []uiTimelineSeg, gapMinutes float64) []uiTimelineSeg {
	if len(in) == 0 {
		return nil
	}
	byApp := map[int64][]uiTimelineSeg{}
	for _, seg := range in {
		byApp[seg.appID] = append(byApp[seg.appID], seg)
	}
	out := make([]uiTimelineSeg, 0, len(in))
	for _, list := range byApp {
		sort.Slice(list, func(i, j int) bool { return list[i].startMin < list[j].startMin })
		cur := list[0]
		for i := 1; i < len(list); i++ {
			next := list[i]
			if next.startMin <= cur.endMin+gapMinutes {
				totalCur := maxF(1, cur.endMin-cur.startMin)
				totalNext := maxF(1, next.endMin-next.startMin)
				mix := (cur.idleRatio*totalCur + next.idleRatio*totalNext) / (totalCur + totalNext)
				cur.endMin = maxF(cur.endMin, next.endMin)
				cur.idleRatio = clampF(mix, 0, 1)
				continue
			}
			out = append(out, cur)
			cur = next
		}
		out = append(out, cur)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].startMin == out[j].startMin {
			return out[i].endMin < out[j].endMin
		}
		return out[i].startMin < out[j].startMin
	})
	return out
}

func formatMinuteClock(mins float64) string {
	total := int(clampF(mins, 0, 24*60))
	if total == 24*60 {
		total = 0
	}
	h := total / 60
	m := total % 60
	return fmt.Sprintf("%02d:%02d", h, m)
}

func shortLabel(name, dur string) string {
	if len([]rune(name)) > 12 {
		r := []rune(name)
		name = string(r[:12]) + "…"
	}
	if dur == "" {
		return name
	}
	return name + " " + dur
}

func localized(ru, en string) string {
	if i18n.Get() == i18n.EN {
		return en
	}
	return ru
}

func (ui *AppUI) renderAppsPage(visible, hidden []store.App) fyne.CanvasObject {
	title := sectionTitle(i18n.T("apps"))
	hint := captionLabel(i18n.T("appsHint"))

	state := &appsPageState{
		ui:      ui,
		visible: append([]store.App(nil), visible...),
		hidden:  append([]store.App(nil), hidden...),
	}

	search := widget.NewEntry()
	search.SetPlaceHolder(i18n.T("searchApps"))
	state.search = search

	tabsHost := container.NewStack()
	state.rebuild = func() {
		q := ""
		if state.search != nil {
			q = state.search.Text
		}
		state.filteredVis = filterApps(state.visible, q)
		state.filteredHid = filterApps(state.hidden, q)
		if state.visList == nil {
			state.visList = ui.buildAppsListBound(state, false)
			state.hidList = ui.buildAppsListBound(state, true)
		} else {
			state.visList.Refresh()
			state.hidList.Refresh()
		}
		tabs := container.NewAppTabs(
			container.NewTabItem(i18n.T("visibleApps"), state.visList),
			container.NewTabItem(i18n.T("hiddenApps"), state.hidList),
		)
		if state.tabIndex >= 0 && state.tabIndex < len(tabs.Items) {
			tabs.SelectIndex(state.tabIndex)
		}
		tabs.OnSelected = func(tab *container.TabItem) {
			for i, it := range tabs.Items {
				if it == tab {
					state.tabIndex = i
					break
				}
			}
		}
		tabsHost.Objects = []fyne.CanvasObject{tabs}
		tabsHost.Refresh()
	}
	state.rebuild()
	search.OnChanged = func(string) {
		q := search.Text
		state.filteredVis = filterApps(state.visible, q)
		state.filteredHid = filterApps(state.hidden, q)
		if state.visList != nil {
			state.visList.Refresh()
		}
		if state.hidList != nil {
			state.hidList.Refresh()
		}
	}

	dark := ui.themeDark()
	return container.NewBorder(
		container.NewVBox(title, hint, search, hairline(dark)),
		nil, nil, nil, tabsHost,
	)
}

func filterApps(apps []store.App, q string) []store.App {
	q = strings.TrimSpace(strings.ToLower(q))
	if q == "" {
		return apps
	}
	out := make([]store.App, 0, len(apps))
	for _, a := range apps {
		name := strings.ToLower(a.DisplayName)
		path := strings.ToLower(a.ExePath)
		base := strings.ToLower(filepath.Base(a.ExePath))
		if strings.Contains(name, q) || strings.Contains(path, q) || strings.Contains(base, q) {
			out = append(out, a)
		}
	}
	return out
}

type appsPageState struct {
	ui          *AppUI
	visible     []store.App
	hidden      []store.App
	filteredVis []store.App
	filteredHid []store.App
	search      *widget.Entry
	visList     *widget.List
	hidList     *widget.List
	tabIndex    int
	rebuild     func()
}

func (s *appsPageState) apps(isHidden bool) []store.App {
	if isHidden {
		return s.filteredHid
	}
	return s.filteredVis
}

func (s *appsPageState) setOverlay(appID int64, enabled bool) {
	flip := func(list []store.App) {
		for i := range list {
			if list[i].ID == appID {
				list[i].OverlayEnabled = enabled
			}
		}
	}
	flip(s.visible)
	flip(s.hidden)
	flip(s.filteredVis)
	flip(s.filteredHid)
}

func (s *appsPageState) moveHidden(appID int64, hide bool) {
	if hide {
		for i, a := range s.visible {
			if a.ID != appID {
				continue
			}
			a.Hidden = true
			s.visible = append(s.visible[:i], s.visible[i+1:]...)
			s.hidden = append(s.hidden, a)
			break
		}
	} else {
		for i, a := range s.hidden {
			if a.ID != appID {
				continue
			}
			a.Hidden = false
			s.hidden = append(s.hidden[:i], s.hidden[i+1:]...)
			s.visible = append(s.visible, a)
			break
		}
	}
	q := ""
	if s.search != nil {
		q = s.search.Text
	}
	s.filteredVis = filterApps(s.visible, q)
	s.filteredHid = filterApps(s.hidden, q)
	if s.visList != nil {
		s.visList.Refresh()
	}
	if s.hidList != nil {
		s.hidList.Refresh()
	}
}

func (ui *AppUI) buildAppsListBound(state *appsPageState, isHiddenTab bool) *widget.List {
	running := map[int64]bool{}
	if ui.collector != nil {
		running = ui.collector.RunningAppIDs()
	}
	var list *widget.List
	list = widget.NewList(
		func() int {
			apps := state.apps(isHiddenTab)
			if len(apps) == 0 {
				return 1
			}
			return len(apps)
		},
		func() fyne.CanvasObject {
			ico := widget.NewIcon(theme.FileApplicationIcon())
			live := widget.NewLabel("")
			live.Importance = widget.HighImportance
			name := widget.NewLabel("name")
			path := widget.NewLabel("path")
			titleRow := container.NewHBox(live, name)
			body := container.NewBorder(nil, nil, ico, nil, container.NewVBox(titleRow, path))
			wrap := newSecondaryWrap(body, nil)
			btns := container.NewHBox(widget.NewButton("o", nil), widget.NewButton("n", nil))
			return container.NewBorder(nil, nil, nil, btns, wrap)
		},
		func(id widget.ListItemID, obj fyne.CanvasObject) {
			apps := state.apps(isHiddenTab)
			row := obj.(*fyne.Container)
			btns, wrapObj := borderRightBoxAndCenter(row)
			wrap := wrapObj.(*secondaryWrap)
			body := wrap.content.(*fyne.Container)
			ico, texts := borderIconAndTexts(body)
			titleRow := texts.Objects[0].(*fyne.Container)
			live := titleRow.Objects[0].(*widget.Label)
			name := titleRow.Objects[1].(*widget.Label)
			path := texts.Objects[1].(*widget.Label)
			overlayBtn := btns.Objects[0].(*widget.Button)
			noteBtn := btns.Objects[1].(*widget.Button)

			if len(apps) == 0 {
				live.SetText("")
				name.SetText(i18n.T("hiddenHint"))
				if !isHiddenTab {
					name.SetText(i18n.T("noData"))
				}
				path.SetText("")
				overlayBtn.Hide()
				noteBtn.Hide()
				wrap.onSecondary = nil
				return
			}
			if id < 0 || id >= len(apps) {
				return
			}
			overlayBtn.Show()
			noteBtn.Show()
			a := apps[id]
			name.SetText(a.DisplayName)
			if running[a.ID] {
				live.SetText("● " + i18n.T("running"))
			} else {
				live.SetText("")
			}
			path.SetText(a.ExePath)
			path.Importance = widget.LowImportance
			if res := icon.ResourceForExe(a.ExePath); res != nil {
				ico.SetResource(res)
			} else {
				ico.SetResource(theme.FileApplicationIcon())
			}
			if a.OverlayEnabled {
				overlayBtn.SetText(i18n.T("overlayOn"))
			} else {
				overlayBtn.SetText(i18n.T("overlayOff"))
			}
			noteBtn.SetText(i18n.T("saveNote"))

			appID := a.ID
			enabled := a.OverlayEnabled
			display := a.DisplayName
			hidden := a.Hidden
			itemID := id
			overlayBtn.OnTapped = func() {
				next := !enabled
				go func() {
					_ = ui.store.SetOverlayEnabled(ui.ctx, appID, next)
					fyne.Do(func() {
						state.setOverlay(appID, next)
						list.RefreshItem(itemID)
					})
				}()
			}
			noteBtn.OnTapped = func() {
				ui.showNoteDialog(appID, display, nil, ui.day)
			}
			wrap.onSecondary = func(e *fyne.PointEvent) {
				ui.showAppContextMenuBound(state, appID, display, hidden, e.AbsolutePosition)
			}
		},
	)
	return list
}

func (ui *AppUI) buildAppsList(apps []store.App, isHiddenTab bool) fyne.CanvasObject {
	// Kept for tests / simple callers — prefer buildAppsListBound.
	state := &appsPageState{
		ui:          ui,
		visible:     apps,
		hidden:      nil,
		filteredVis: apps,
		filteredHid: nil,
	}
	if isHiddenTab {
		state.hidden = apps
		state.filteredHid = apps
		state.visible = nil
		state.filteredVis = nil
	}
	return ui.buildAppsListBound(state, isHiddenTab)
}

func borderRightBoxAndCenter(row *fyne.Container) (*fyne.Container, fyne.CanvasObject) {
	var right *fyne.Container
	var center fyne.CanvasObject
	for _, obj := range row.Objects {
		if c, ok := obj.(*fyne.Container); ok {
			if len(c.Objects) > 0 {
				if _, isBtn := c.Objects[0].(*widget.Button); isBtn {
					right = c
					continue
				}
			}
		}
		if _, ok := obj.(*secondaryWrap); ok {
			center = obj
			continue
		}
		if obj != nil && right != obj {
			center = obj
		}
	}
	return right, center
}

func (ui *AppUI) showAppContextMenuBound(state *appsPageState, appID int64, displayName string, hidden bool, pos fyne.Position) {
	hideLabel := i18n.T("hide")
	if hidden {
		hideLabel = i18n.T("unhide")
	}
	menu := fyne.NewMenu("",
		fyne.NewMenuItem(i18n.T("rename"), func() {
			ui.promptRename(appID, displayName)
		}),
		fyne.NewMenuItem(hideLabel, func() {
			go func() {
				_ = ui.store.SetHidden(ui.ctx, appID, !hidden)
				fyne.Do(func() {
					if state != nil && ui.page == "apps" {
						state.moveHidden(appID, !hidden)
						return
					}
					page := ui.page
					if page == "" {
						page = "today"
					}
					ui.showPage(page)
				})
			}()
		}),
	)
	widget.ShowPopUpMenuAtPosition(menu, ui.win.Canvas(), pos)
}

func (ui *AppUI) showAppContextMenu(appID int64, displayName string, hidden bool, pos fyne.Position) {
	ui.showAppContextMenuBound(nil, appID, displayName, hidden, pos)
}

func (ui *AppUI) promptRename(appID int64, current string) {
	entry := widget.NewEntry()
	entry.SetText(current)
	form := []*widget.FormItem{{Text: i18n.T("renameTitle"), Widget: entry}}
	d := dialog.NewForm(i18n.T("rename"), i18n.T("save"), i18n.T("cancel"), form, func(ok bool) {
		if !ok {
			return
		}
		name := entry.Text
		go func() {
			if err := ui.store.RenameApp(ui.ctx, appID, name); err != nil {
				fyne.Do(func() { dialog.ShowError(err, ui.win) })
				return
			}
			fyne.Do(func() { ui.showPage(ui.page) })
		}()
	}, ui.win)
	d.Resize(fyne.NewSize(360, 160))
	d.Show()
}

func (ui *AppUI) renderSettingsPage(s store.Settings, templates []store.MarkerTemplate) fyne.CanvasObject {
	title := sectionTitle(i18n.T("settings"))
	hint := captionLabel(i18n.T("settingsHint"))

	idleEntry := widget.NewEntry()
	idleEntry.SetText(strconv.Itoa(s.IdleMinutes))
	askCheck := widget.NewCheck(i18n.T("askOnClose"), nil)
	askCheck.SetChecked(s.AskNoteOnClose)
	langSelect := widget.NewSelect([]string{"ru", "en"}, nil)
	langSelect.SetSelected(s.Language)

	themeKeys := []string{"system", "light", "dark"}
	themeLabels := []string{i18n.T("themeSystem"), i18n.T("themeLight"), i18n.T("themeDark")}
	themeSelect := widget.NewSelect(themeLabels, nil)
	themeIdx := 0
	for i, k := range themeKeys {
		if k == s.Theme {
			themeIdx = i
			break
		}
	}
	themeSelect.SetSelectedIndex(themeIdx)

	autoCheck := widget.NewCheck(i18n.T("autostart"), nil)
	autoCheck.SetChecked(s.Autostart)
	st := ui.refreshAutostartStatus()
	statusLbl := captionLabel(autostartStatusText(st))
	repairBtn := toolButton(i18n.T("autostartRepair"), func() {
		go func() {
			ui.settings.Autostart = true
			_ = ui.store.SaveSettings(ui.ctx, ui.settings)
			fyne.Do(func() {
				ui.syncAutostart(true)
				ui.showPage("settings")
			})
		}()
	})
	if st.Effective || !s.Autostart {
		repairBtn.Hide()
	}

	tplBox := container.NewVBox()
	for _, t := range templates {
		t := t
		chip := markerChip(templateLabel(t), t.Color)
		row := container.NewBorder(nil, nil, chip, nil)
		if !t.IsSystem {
			del := toolButton(i18n.T("delete"), func() {
				go func() {
					_ = ui.store.DeleteTemplate(ui.ctx, t.ID)
					fyne.Do(func() { ui.showPage("settings") })
				}()
			})
			row = container.NewBorder(nil, nil, chip, del)
		}
		tplBox.Add(row)
	}
	newTpl := widget.NewEntry()
	newTpl.SetPlaceHolder(i18n.T("addTemplate"))
	addTpl := softChipButton(i18n.T("addTemplate"), func() {
		label := newTpl.Text
		if label == "" {
			return
		}
		go func() {
			_, _ = ui.store.CreateTemplate(ui.ctx, label, label, label, "#4A6FA5")
			fyne.Do(func() { ui.showPage("settings") })
		}()
	})

	save := widget.NewButton(i18n.T("save"), func() {
		mins, _ := strconv.Atoi(idleEntry.Text)
		if mins < 1 {
			mins = 5
		}
		themeKey := themeKeys[0]
		if i := themeSelect.SelectedIndex(); i >= 0 && i < len(themeKeys) {
			themeKey = themeKeys[i]
		}
		next := store.Settings{
			IdleMinutes:    mins,
			AskNoteOnClose: askCheck.Checked,
			Language:       langSelect.Selected,
			Theme:          themeKey,
			Autostart:      autoCheck.Checked,
			OnboardingDone: true,
		}
		go func() {
			err := ui.store.SaveSettings(ui.ctx, next)
			if err != nil {
				fyne.Do(func() { dialog.ShowError(err, ui.win) })
				return
			}
			ui.collector.SetIdleMinutes(next.IdleMinutes)
			fyne.Do(func() {
				ui.settings = next
				i18n.Set(next.Language)
				ui.applyTheme(next.Theme)
				ui.syncAutostart(next.Autostart)
				ui.buildShell()
				ui.refreshNavLabels()
				ui.showPage("settings")
			})
		}()
	})
	save.Importance = widget.HighImportance

	dark := ui.themeDark()
	general := container.NewVBox(
		title, hint, hairline(dark),
		captionLabel(i18n.T("idleMinutes")), idleEntry,
		askCheck,
		captionLabel(i18n.T("language")), langSelect,
		captionLabel(i18n.T("theme")), themeSelect,
		autoCheck, statusLbl, repairBtn,
		save,
		hairline(dark),
		sectionTitle(i18n.T("templates")),
		tplBox,
		container.NewBorder(nil, nil, nil, addTpl, newTpl),
	)
	return container.NewVScroll(general)
}

func (ui *AppUI) showNoteDialog(appID int64, displayName string, sessionID *int64, day string) {
	templates, _ := ui.store.ListTemplates(ui.ctx)
	prev, _ := ui.store.GetLastNote(ui.ctx, appID)
	history, _ := ui.store.ListNotes(ui.ctx, appID, 8)

	comment := widget.NewMultiLineEntry()
	comment.SetMinRowsVisible(3)
	labels := make([]string, 0, len(templates)+1)
	labels = append(labels, "—")
	indexToID := map[int]*int64{0: nil}
	selectedIdx := 0
	for i, t := range templates {
		t := t
		id := t.ID
		labels = append(labels, templateLabel(t))
		indexToID[i+1] = &id
		if prev != nil && prev.TemplateID != nil && *prev.TemplateID == id {
			selectedIdx = i + 1
		}
	}
	if prev != nil {
		comment.SetText(prev.Comment)
	}
	sel := widget.NewSelect(labels, func(string) {})
	sel.SetSelectedIndex(selectedIdx)

	histBox := container.NewVBox(sectionTitle(i18n.T("noteHistory")))
	if len(history) == 0 {
		histBox.Add(captionLabel("—"))
	} else {
		for _, n := range history {
			n := n
			row := container.NewHBox()
			if n.Template != nil {
				row.Add(markerChip(templateLabel(*n.Template), n.Template.Color))
			}
			meta := captionLabel(n.Day + "  " + n.Comment)
			row.Add(meta)
			histBox.Add(row)
		}
	}

	form := []*widget.FormItem{
		{Text: i18n.T("template"), Widget: sel},
		{Text: i18n.T("comment"), Widget: comment},
	}
	title := i18n.T("saveNote") + " · " + displayName
	if prev != nil {
		title = i18n.T("saveNote") + " · " + displayName + " · " + i18n.T("fromLast")
	}
	d := dialog.NewCustomConfirm(title, i18n.T("save"), i18n.T("cancel"),
		container.NewVBox(widget.NewForm(form...), histBox),
		func(ok bool) {
			if !ok {
				return
			}
			selected := indexToID[sel.SelectedIndex()]
			_, err := ui.store.SaveNote(ui.ctx, store.SaveNoteInput{
				AppID: appID, SessionID: sessionID, Day: day, TemplateID: selected, Comment: comment.Text,
			})
			if err != nil {
				dialog.ShowError(err, ui.win)
				return
			}
			if ui.page == "today" {
				ui.showPage("today")
			}
		}, ui.win)
	d.Resize(fyne.NewSize(460, 420))
	d.Show()
}

func (ui *AppUI) showOverlay(info store.OverlayInfo) {
	if info.LastNote == nil {
		return
	}
	ui.overlaysMu.Lock()
	if old, ok := ui.overlays[info.AppID]; ok {
		old.Close()
		delete(ui.overlays, info.AppID)
	}
	ui.overlaysMu.Unlock()

	w := ui.fyneApp.NewWindow(info.DisplayName)
	w.SetIcon(assets.IconForTheme(ui.themeDark()))
	w.Resize(fyne.NewSize(440, 220))
	w.SetFixedSize(true)

	title := widget.NewLabelWithStyle(info.DisplayName, fyne.TextAlignLeading, fyne.TextStyle{Bold: true})
	note := widget.NewLabel(i18n.T("lastNote") + ": " + fmtNote(info.LastNote))
	note.Wrapping = fyne.TextWrapWord

	var iconWidget fyne.CanvasObject = layout.NewSpacer()
	if res := icon.ResourceForExe(info.ExePath); res != nil {
		iconWidget = widget.NewIcon(res)
	}

	openBtn := widget.NewButton(i18n.T("openAnyway"), func() {
		ui.dismissOverlay(info.AppID)
	})
	openBtn.Importance = widget.HighImportance
	disableBtn := widget.NewButton(i18n.T("disableForApp"), func() {
		go func() {
			_ = ui.store.SetOverlayEnabled(ui.ctx, info.AppID, false)
		}()
		ui.dismissOverlay(info.AppID)
	})

	header := container.NewBorder(nil, nil, iconWidget, nil, title)
	box := container.NewVBox(header, note, container.NewHBox(openBtn, disableBtn))
	w.SetContent(container.NewPadded(box))
	w.SetOnClosed(func() {
		ui.overlaysMu.Lock()
		if ui.overlays[info.AppID] == w {
			delete(ui.overlays, info.AppID)
		}
		ui.overlaysMu.Unlock()
	})

	ui.overlaysMu.Lock()
	ui.overlays[info.AppID] = w
	ui.overlaysMu.Unlock()
	w.Show()
}

func (ui *AppUI) dismissOverlay(appID int64) {
	ui.overlaysMu.Lock()
	w := ui.overlays[appID]
	delete(ui.overlays, appID)
	ui.overlaysMu.Unlock()
	if w != nil {
		w.Close()
	}
}

func (ui *AppUI) showOnboarding() {
	step := 0
	steps := [][2]string{
		{"onboard1t", "onboard1"},
		{"onboard2t", "onboard2"},
		{"onboard3t", "onboard3"},
		{"onboard4t", "onboard4"},
	}
	title := widget.NewLabelWithStyle(i18n.T(steps[0][0]), fyne.TextAlignLeading, fyne.TextStyle{Bold: true})
	body := widget.NewLabel(i18n.T(steps[0][1]))
	body.Wrapping = fyne.TextWrapWord
	btn := widget.NewButton(i18n.T("next"), nil)
	btn.Importance = widget.HighImportance
	finish := func(enableAuto bool) {
		s := ui.settings
		s.OnboardingDone = true
		if enableAuto {
			s.Autostart = true
		}
		_ = ui.store.SaveSettings(ui.ctx, s)
		ui.settings = s
		if enableAuto {
			ui.syncAutostart(true)
		}
		ui.showPage("today")
		if ui.startHidden {
			ui.win.Hide()
		} else {
			ui.win.Show()
			applyNativeWindowChrome(i18n.T("brand"), ui.themeDark())
		}
	}
	btn.OnTapped = func() {
		if step < len(steps)-1 {
			step++
			title.SetText(i18n.T(steps[step][0]))
			body.SetText(i18n.T(steps[step][1]))
			if step == len(steps)-1 {
				btn.SetText(i18n.T("enableAutostart"))
			}
			return
		}
		finish(true)
	}
	skip := widget.NewButton(i18n.T("skipAutostart"), func() {
		if step < len(steps)-1 {
			step = len(steps) - 1
			title.SetText(i18n.T(steps[step][0]))
			body.SetText(i18n.T(steps[step][1]))
			btn.SetText(i18n.T("enableAutostart"))
			return
		}
		finish(false)
	})
	skip.Importance = widget.LowImportance
	brand := widget.NewLabelWithStyle(i18n.T("brand"), fyne.TextAlignLeading, fyne.TextStyle{Bold: true})
	ui.content.Objects = []fyne.CanvasObject{
		container.NewCenter(container.NewVBox(brand, title, body, container.NewHBox(btn, skip))),
	}
	ui.content.Refresh()
	ui.win.Show()
	applyNativeWindowChrome(i18n.T("brand"), ui.themeDark())
}
