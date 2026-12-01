package ui

import (
	"fmt"
	"image/color"
	"math"
	"sort"
	"time"

	"SpendPCTime/internal/i18n"
	"SpendPCTime/internal/store"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

const (
	dayMinutes     = 24 * 60
	laneHeight     = float32(28)
	laneGap        = float32(6)
	scaleHeight    = float32(20)
	timelinePad    = float32(4)
	timelineMinW   = float32(480)
	timelineMinH   = float32(140)
	minViewMinutes = 30.0 // closest zoom = 30 minutes
	maxTickLabels  = 12
)

type timelineWidget struct {
	widget.BaseWidget
	ui        *AppUI
	lanes     [][]uiTimelineSeg
	appByID   map[int64]store.AppDayStat
	hoverInfo *canvas.Text
	rangeLbl  *widget.Label
	gaps      []offlineGap
	gapCount  int

	viewStart float64 // minutes from day start
	viewEnd   float64

	dragging  bool
	dragMoved bool
	dragLastX float32

	objects []fyne.CanvasObject
	size    fyne.Size
}

func newTimelineWidget(ui *AppUI, lanes [][]uiTimelineSeg, appByID map[int64]store.AppDayStat, hoverInfo *canvas.Text, rangeLbl *widget.Label) *timelineWidget {
	vs, ve := ui.timelineViewStart, ui.timelineViewEnd
	if ve <= vs || ve-vs > dayMinutes || vs < 0 || ve > dayMinutes {
		vs, ve = 0, dayMinutes
	}
	w := &timelineWidget{
		ui:        ui,
		lanes:     lanes,
		appByID:   appByID,
		hoverInfo: hoverInfo,
		rangeLbl:  rangeLbl,
		viewStart: vs,
		viewEnd:   ve,
	}
	w.ExtendBaseWidget(w)
	w.updateRangeLabel()
	return w
}

func (w *timelineWidget) CreateRenderer() fyne.WidgetRenderer {
	w.rebuild()
	return &timelineRenderer{w: w}
}

func (w *timelineWidget) MinSize() fyne.Size {
	h := timelinePad + float32(len(w.lanes))*(laneHeight+laneGap) + scaleHeight + timelinePad
	if h < timelineMinH {
		h = timelineMinH
	}
	return fyne.NewSize(timelineMinW, h)
}

func (w *timelineWidget) Resize(size fyne.Size) {
	w.size = size
	w.BaseWidget.Resize(size)
	w.layoutObjects()
}

func (w *timelineWidget) viewSpan() float64 {
	span := w.viewEnd - w.viewStart
	if span < minViewMinutes {
		return minViewMinutes
	}
	return span
}

func (w *timelineWidget) persistView() {
	if w.ui == nil {
		return
	}
	w.ui.timelineViewStart = w.viewStart
	w.ui.timelineViewEnd = w.viewEnd
	w.updateRangeLabel()
}

func (w *timelineWidget) updateRangeLabel() {
	if w.rangeLbl == nil {
		return
	}
	if w.viewStart <= 0 && w.viewEnd >= dayMinutes {
		w.rangeLbl.SetText(i18n.T("fullDay"))
		return
	}
	w.rangeLbl.SetText(fmt.Sprintf("%s–%s", formatMinuteClock(w.viewStart), formatMinuteClock(w.viewEnd)))
}

func (w *timelineWidget) setView(start, end float64) {
	span := end - start
	if span < minViewMinutes {
		mid := (start + end) / 2
		start = mid - minViewMinutes/2
		end = mid + minViewMinutes/2
	}
	if span > dayMinutes {
		start, end = 0, dayMinutes
	}
	if start < 0 {
		end -= start
		start = 0
	}
	if end > dayMinutes {
		start -= end - dayMinutes
		end = dayMinutes
	}
	if start < 0 {
		start = 0
	}
	w.viewStart = start
	w.viewEnd = end
	w.persistView()
	w.rebuild()
	w.Refresh()
}

func (w *timelineWidget) zoomAt(factor float64, anchorMin float64) {
	span := w.viewSpan()
	newSpan := span * factor
	if newSpan < minViewMinutes {
		newSpan = minViewMinutes
	}
	if newSpan > dayMinutes {
		w.setView(0, dayMinutes)
		return
	}
	// Keep anchor under the same relative position.
	rel := 0.5
	if span > 0 {
		rel = (anchorMin - w.viewStart) / span
	}
	rel = clampF(rel, 0, 1)
	start := anchorMin - rel*newSpan
	end := start + newSpan
	w.setView(start, end)
}

func (w *timelineWidget) zoomIn() {
	anchor := (w.viewStart + w.viewEnd) / 2
	w.zoomAt(0.6, anchor)
}

func (w *timelineWidget) zoomOut() {
	anchor := (w.viewStart + w.viewEnd) / 2
	w.zoomAt(1.0/0.6, anchor)
}

func (w *timelineWidget) resetZoom() {
	w.setView(0, dayMinutes)
}

func (w *timelineWidget) pan(deltaMin float64) {
	w.setView(w.viewStart+deltaMin, w.viewEnd+deltaMin)
}

func (w *timelineWidget) Tapped(e *fyne.PointEvent) {
	if w.dragMoved {
		w.dragMoved = false
		return
	}
	if seg, ok := w.hitTest(e.Position); ok {
		w.ui.showNoteDialog(seg.appID, seg.displayName, nil, w.ui.day)
	}
}

func (w *timelineWidget) TappedSecondary(e *fyne.PointEvent) {
	if seg, ok := w.hitTest(e.Position); ok {
		w.ui.showAppContextMenu(seg.appID, seg.displayName, false, e.AbsolutePosition)
	}
}

func (w *timelineWidget) Dragged(e *fyne.DragEvent) {
	if !w.dragging {
		w.dragging = true
		w.dragMoved = false
		w.dragLastX = e.Position.X
	}
	dx := e.Position.X - w.dragLastX
	if dx == 0 && e.Dragged.DX == 0 {
		return
	}
	if abs32(dx) > 2 || abs32(e.Dragged.DX) > 2 {
		w.dragMoved = true
	}
	w.dragLastX = e.Position.X
	usable := w.size.Width - timelinePad*2
	if usable < 1 {
		return
	}
	delta := e.Dragged.DX
	if delta == 0 {
		delta = dx
	}
	deltaMin := -float64(delta) / float64(usable) * w.viewSpan()
	if deltaMin == 0 {
		return
	}
	// If viewing the full day, zoom into a 6h window around cursor first so pan is useful.
	if w.viewStart <= 0 && w.viewEnd >= dayMinutes {
		anchor := w.xToMin(e.Position.X)
		w.setView(anchor-3*60, anchor+3*60)
		return
	}
	w.pan(deltaMin)
}

func (w *timelineWidget) DragEnd() {
	w.dragging = false
}

func abs32(v float32) float32 {
	if v < 0 {
		return -v
	}
	return v
}

func (w *timelineWidget) Scrolled(e *fyne.ScrollEvent) {
	anchor := w.xToMin(e.Position.X)
	// Inverted vs previous: scroll up = zoom in, scroll down = zoom out.
	if e.Scrolled.DY > 0 {
		w.zoomAt(0.8, anchor)
	} else if e.Scrolled.DY < 0 {
		w.zoomAt(1.25, anchor)
	}
}

func (w *timelineWidget) MouseIn(*desktop.MouseEvent) {}

func timelineHintText() string {
	return i18n.T("timelineHint")
}

func (w *timelineWidget) MouseMoved(e *desktop.MouseEvent) {
	if w.hoverInfo == nil || w.dragging {
		return
	}
	if seg, ok := w.hitTest(e.Position); ok {
		w.hoverInfo.Text = fmt.Sprintf("%s | %s-%s | %s",
			seg.displayName,
			formatMinuteClock(seg.startMin),
			formatMinuteClock(seg.endMin),
			fmtDuration(seg.activeSecs+seg.idleSecs),
		)
		w.hoverInfo.Refresh()
		return
	}
	min := w.xToMin(e.Position.X)
	for _, g := range w.gaps {
		if min >= g.startMin && min < g.endMin {
			w.hoverInfo.Text = fmt.Sprintf("%s | %s-%s", i18n.T("offline"), formatMinuteClock(g.startMin), formatMinuteClock(g.endMin))
			w.hoverInfo.Refresh()
			return
		}
	}
	w.hoverInfo.Text = timelineHintText()
	w.hoverInfo.Refresh()
}

func (w *timelineWidget) MouseOut() {
	if w.hoverInfo != nil {
		w.hoverInfo.Text = timelineHintText()
		w.hoverInfo.Refresh()
	}
}

func (w *timelineWidget) FocusGained()   {}
func (w *timelineWidget) FocusLost()     {}
func (w *timelineWidget) TypedRune(rune) {}

func (w *timelineWidget) TypedKey(e *fyne.KeyEvent) {
	step := w.viewSpan() * 0.2
	switch e.Name {
	case fyne.KeyLeft:
		w.pan(-step)
	case fyne.KeyRight:
		w.pan(step)
	case fyne.KeyUp:
		w.zoomIn()
	case fyne.KeyDown:
		w.zoomOut()
	case fyne.KeyHome:
		w.resetZoom()
	}
}

func (w *timelineWidget) lanesTop() float32 {
	return timelinePad
}

func (w *timelineWidget) xToMin(x float32) float64 {
	usable := w.size.Width - timelinePad*2
	if usable <= 0 {
		return w.viewStart
	}
	rel := float64((x - timelinePad) / usable)
	rel = clampF(rel, 0, 1)
	return w.viewStart + rel*w.viewSpan()
}

func (w *timelineWidget) minToX(min float64, usable float32) float32 {
	return float32((min-w.viewStart)/w.viewSpan()) * usable
}

func (w *timelineWidget) hitTest(pos fyne.Position) (uiTimelineSeg, bool) {
	y0 := w.lanesTop()
	for i, lane := range w.lanes {
		top := y0 + float32(i)*(laneHeight+laneGap)
		bottom := top + laneHeight
		if pos.Y < top || pos.Y > bottom {
			continue
		}
		min := w.xToMin(pos.X)
		for _, seg := range lane {
			if min >= seg.startMin && min < seg.endMin {
				return seg, true
			}
		}
	}
	return uiTimelineSeg{}, false
}

func (w *timelineWidget) tickStep() float64 {
	span := w.viewSpan()
	switch {
	case span > 12*60:
		return 3 * 60
	case span > 6*60:
		return 60
	case span > 2*60:
		return 30
	case span > 60:
		return 15
	case span > 30:
		return 10
	default:
		return 5
	}
}

func (w *timelineWidget) tickMinutes() []float64 {
	step := w.tickStep()
	start := math.Ceil(w.viewStart/step) * step
	out := make([]float64, 0, maxTickLabels+2)
	for t := start; t <= w.viewEnd+0.001; t += step {
		if t < w.viewStart-0.001 || t > w.viewEnd+0.001 {
			continue
		}
		out = append(out, t)
		if len(out) > maxTickLabels {
			break
		}
	}
	if len(out) == 0 {
		out = append(out, w.viewStart, w.viewEnd)
	}
	return out
}

func (w *timelineWidget) rebuild() {
	objs := make([]fyne.CanvasObject, 0, 96)
	dark := false
	if w.ui != nil {
		dark = w.ui.themeDark()
	}
	laneBG := color.NRGBA{R: 0x90, G: 0x9A, B: 0xA7, A: 0x14}
	tickCol := color.NRGBA{R: 0x6B, G: 0x72, B: 0x80, A: 0xFF}
	gapFill := color.NRGBA{R: 0x90, G: 0x9A, B: 0xA7, A: 0x28}
	if dark {
		laneBG = color.NRGBA{R: 0xFF, G: 0xFF, B: 0xFF, A: 0x0C}
		tickCol = color.NRGBA{R: 0xE8, G: 0xEC, B: 0xF1, A: 0x66}
		gapFill = color.NRGBA{R: 0xFF, G: 0xFF, B: 0xFF, A: 0x10}
	}

	// Offline gaps across the first lane row (day overview).
	gapRects := 0
	if len(w.lanes) > 0 {
		gaps := offlineGaps(w.lanes)
		for range gaps {
			r := canvas.NewRectangle(gapFill)
			r.CornerRadius = 2
			objs = append(objs, r)
			gapRects++
		}
		w.gapCount = gapRects
		w.gaps = gaps
	} else {
		w.gapCount = 0
		w.gaps = nil
	}

	for _, lane := range w.lanes {
		bg := canvas.NewRectangle(laneBG)
		bg.CornerRadius = 8
		objs = append(objs, bg)
		for _, seg := range lane {
			baseFill := seg.color
			baseFill.A = 230
			baseRect := canvas.NewRectangle(baseFill)
			baseRect.CornerRadius = 6
			objs = append(objs, baseRect)

			idleFill := blendWithWhite(seg.color, 0.72)
			if w.ui != nil {
				idleFill = w.ui.idleBlend(seg.color)
			}
			idleRect := canvas.NewRectangle(idleFill)
			idleRect.CornerRadius = 0
			objs = append(objs, idleRect)

			durSec := seg.activeSecs + seg.idleSecs
			txt := ""
			vis := math.Min(seg.endMin, w.viewEnd) - math.Max(seg.startMin, w.viewStart)
			if vis > 0 && durSec >= 25*60 {
				txt = shortLabel(seg.displayName, fmtDuration(durSec))
			} else if vis > 0 && durSec >= 5*60 {
				txt = shortLabel(seg.displayName, "")
			}
			label := canvas.NewText(txt, color.NRGBA{R: 0xFF, G: 0xFF, B: 0xFF, A: 0xF0})
			label.TextSize = 11
			label.TextStyle = fyne.TextStyle{Bold: true}
			objs = append(objs, label)
		}
	}

	axis := canvas.NewRectangle(color.NRGBA{R: 0x90, G: 0x9A, B: 0xA7, A: 0x55})
	if dark {
		axis.FillColor = color.NRGBA{R: 0xFF, G: 0xFF, B: 0xFF, A: 0x22}
	}
	objs = append(objs, axis)

	for i := 0; i < maxTickLabels+2; i++ {
		lbl := canvas.NewText("", theme.ForegroundColor())
		lbl.TextSize = 11
		lbl.Color = tickCol
		lbl.Hide()
		objs = append(objs, lbl)
	}

	w.objects = objs
	w.layoutObjects()
}

type offlineGap struct {
	startMin, endMin float64
}

func offlineGaps(lanes [][]uiTimelineSeg) []offlineGap {
	type iv struct{ a, b float64 }
	var covered []iv
	for _, lane := range lanes {
		for _, seg := range lane {
			covered = append(covered, iv{seg.startMin, seg.endMin})
		}
	}
	if len(covered) == 0 {
		return []offlineGap{{0, dayMinutes}}
	}
	sort.Slice(covered, func(i, j int) bool { return covered[i].a < covered[j].a })
	merged := []iv{covered[0]}
	for _, c := range covered[1:] {
		last := &merged[len(merged)-1]
		if c.a <= last.b {
			if c.b > last.b {
				last.b = c.b
			}
			continue
		}
		merged = append(merged, c)
	}
	var gaps []offlineGap
	cursor := 0.0
	for _, m := range merged {
		if m.a-cursor >= 5 { // >= 5 minutes
			gaps = append(gaps, offlineGap{cursor, m.a})
		}
		cursor = m.b
	}
	if dayMinutes-cursor >= 5 {
		gaps = append(gaps, offlineGap{cursor, dayMinutes})
	}
	return gaps
}

func (w *timelineWidget) layoutObjects() {
	if w.size.Width <= 0 {
		return
	}
	pad := timelinePad
	usable := w.size.Width - pad*2
	if usable < 40 {
		usable = 40
	}
	idx := 0
	y0 := w.lanesTop()

	// Offline gaps sit behind lanes (same Y as first lane row).
	for i := 0; i < w.gapCount; i++ {
		if idx >= len(w.objects) {
			return
		}
		r := w.objects[idx].(*canvas.Rectangle)
		if i < len(w.gaps) {
			g := w.gaps[i]
			cs := math.Max(g.startMin, w.viewStart)
			ce := math.Min(g.endMin, w.viewEnd)
			if ce > cs {
				r.Show()
				x := pad + w.minToX(cs, usable)
				width := w.minToX(ce, usable) - w.minToX(cs, usable)
				if width < 2 {
					width = 2
				}
				r.Move(fyne.NewPos(x, y0+4))
				r.Resize(fyne.NewSize(width, laneHeight-8))
			} else {
				r.Hide()
			}
		} else {
			r.Hide()
		}
		idx++
	}

	for _, lane := range w.lanes {
		if idx >= len(w.objects) {
			return
		}
		bg := w.objects[idx].(*canvas.Rectangle)
		bg.Move(fyne.NewPos(pad, y0))
		bg.Resize(fyne.NewSize(usable, laneHeight))
		idx++

		for _, seg := range lane {
			if idx+2 >= len(w.objects) {
				return
			}
			baseRect := w.objects[idx].(*canvas.Rectangle)
			idleRect := w.objects[idx+1].(*canvas.Rectangle)
			label := w.objects[idx+2].(*canvas.Text)

			clipStart := math.Max(seg.startMin, w.viewStart)
			clipEnd := math.Min(seg.endMin, w.viewEnd)
			if clipEnd <= clipStart {
				baseRect.Hide()
				idleRect.Hide()
				label.Hide()
				idx += 3
				continue
			}
			baseRect.Show()
			label.Show()

			x := pad + w.minToX(clipStart, usable)
			width := w.minToX(clipEnd, usable) - w.minToX(clipStart, usable)
			if width < 3 {
				width = 3
			}

			total := float64(seg.activeSecs + seg.idleSecs)
			activeRatio := 1.0
			if total > 0 {
				activeRatio = float64(seg.activeSecs) / total
			}
			activeW := float32(activeRatio) * width
			idleW := width - activeW

			baseRect.Move(fyne.NewPos(x, y0+2))
			baseRect.Resize(fyne.NewSize(width, laneHeight-4))
			if idleW > 0.5 {
				idleRect.Show()
				idleRect.Move(fyne.NewPos(x+activeW, y0+2))
				idleRect.Resize(fyne.NewSize(idleW, laneHeight-4))
			} else {
				idleRect.Hide()
			}
			label.Move(fyne.NewPos(x+6, y0+6))
			label.Resize(fyne.NewSize(width-10, 16))
			idx += 3
		}
		y0 += laneHeight + laneGap
	}

	if idx >= len(w.objects) {
		return
	}
	axis := w.objects[idx].(*canvas.Rectangle)
	axisY := y0 + 2
	axis.Move(fyne.NewPos(pad, axisY))
	axis.Resize(fyne.NewSize(usable, 1))
	idx++

	ticks := w.tickMinutes()
	for i := 0; i < maxTickLabels+2; i++ {
		if idx >= len(w.objects) {
			return
		}
		lbl := w.objects[idx].(*canvas.Text)
		if i < len(ticks) {
			t := ticks[i]
			lbl.Text = formatMinuteClock(t)
			lbl.Show()
			x := pad + w.minToX(t, usable) - 14
			lbl.Move(fyne.NewPos(x, axisY+4))
			lbl.Resize(fyne.NewSize(36, scaleHeight))
		} else {
			lbl.Hide()
		}
		idx++
	}
}

type timelineRenderer struct {
	w *timelineWidget
}

func (r *timelineRenderer) Layout(size fyne.Size) {
	r.w.size = size
	r.w.layoutObjects()
}

func (r *timelineRenderer) MinSize() fyne.Size { return r.w.MinSize() }

func (r *timelineRenderer) Objects() []fyne.CanvasObject { return r.w.objects }

func (r *timelineRenderer) Refresh() {
	r.w.rebuild()
	canvas.Refresh(r.w)
}

func (r *timelineRenderer) Destroy() {}

var _ fyne.Tappable = (*timelineWidget)(nil)
var _ fyne.SecondaryTappable = (*timelineWidget)(nil)
var _ fyne.Scrollable = (*timelineWidget)(nil)
var _ fyne.Draggable = (*timelineWidget)(nil)
var _ fyne.Focusable = (*timelineWidget)(nil)
var _ desktop.Hoverable = (*timelineWidget)(nil)

func (ui *AppUI) buildPackedTimeline(stats store.DayStats) fyne.CanvasObject {
	if len(stats.Segments) == 0 {
		return emptyState(ui.themeDark(), i18n.T("noData"), i18n.T("trackingBg"))
	}

	appByID := make(map[int64]store.AppDayStat, len(stats.Apps))
	for _, a := range stats.Apps {
		appByID[a.AppID] = a
	}
	dayStartLocal, err := time.ParseInLocation("2006-01-02", ui.day, time.Local)
	if err != nil {
		dayStartLocal = time.Now().In(time.Local).Truncate(24 * time.Hour)
	}
	segments := make([]uiTimelineSeg, 0, len(stats.Segments))
	for _, raw := range stats.Segments {
		if _, ok := appByID[raw.AppID]; !ok {
			continue
		}
		startLocal := time.Unix(raw.StartUnix, 0).In(time.Local)
		endLocal := time.Unix(raw.EndUnix, 0).In(time.Local)
		startMin := clampF(startLocal.Sub(dayStartLocal).Minutes(), 0, dayMinutes)
		endMin := clampF(endLocal.Sub(dayStartLocal).Minutes(), 0, dayMinutes)
		if endMin <= startMin {
			continue
		}
		active := raw.ActiveSecs
		idle := raw.IdleSecs
		if active+idle <= 0 {
			active = int64((endMin - startMin) * 60)
		}
		idleRatio := 0.0
		if active+idle > 0 {
			idleRatio = float64(idle) / float64(active+idle)
		}
		segments = append(segments, uiTimelineSeg{
			appID:       raw.AppID,
			displayName: raw.DisplayName,
			startMin:    startMin,
			endMin:      endMin,
			color:       appTrackColor(raw.AppID),
			idleRatio:   idleRatio,
			activeSecs:  active,
			idleSecs:    idle,
		})
	}
	if len(segments) == 0 {
		return emptyState(ui.themeDark(), i18n.T("noData"), i18n.T("trackingBg"))
	}
	sort.Slice(segments, func(i, j int) bool {
		if segments[i].startMin == segments[j].startMin {
			return (segments[i].endMin - segments[i].startMin) > (segments[j].endMin - segments[j].startMin)
		}
		return segments[i].startMin < segments[j].startMin
	})
	lanes := packTimelineLanes(segments)

	hoverInfo := compactHint(timelineHintText(), ui.themeDark())
	hintH := canvas.NewRectangle(color.NRGBA{})
	hintH.SetMinSize(fyne.NewSize(1, 14))
	hintRow := container.NewStack(hintH, hoverInfo)

	rangeLbl := widget.NewLabel(i18n.T("fullDay"))
	rangeLbl.TextStyle = fyne.TextStyle{Bold: true}

	board := newTimelineWidget(ui, lanes, appByID, hoverInfo, rangeLbl)
	ui.timelineBoard = board

	zoomIn := toolButton("+", board.zoomIn)
	zoomOut := toolButton("-", board.zoomOut)
	reset := toolButton(i18n.T("day"), board.resetZoom)

	toolbar := container.NewBorder(nil, nil,
		container.NewHBox(sectionTitle(i18n.T("timeline")), rangeLbl),
		container.NewHBox(zoomOut, zoomIn, reset),
		nil,
	)

	scroll := container.NewVScroll(board)
	scroll.SetMinSize(fyne.NewSize(timelineMinW, timelineMinH))

	head := container.New(&tightVBox{gap: 2}, toolbar, hintRow)
	return container.NewBorder(head, nil, nil, nil, scroll)
}
