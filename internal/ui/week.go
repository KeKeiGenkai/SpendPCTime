package ui

import (
	"fmt"
	"image/color"
	"time"

	"SpendPCTime/internal/i18n"
	"SpendPCTime/internal/store"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
)

func dayFocusPercent(stats store.DayStats) int {
	var active, idle int64
	for _, a := range stats.Apps {
		active += a.ActiveSeconds
		idle += a.IdleSeconds
	}
	if active+idle == 0 {
		for _, h := range stats.Hours {
			active += h.ActiveSeconds
			idle += h.IdleSeconds
		}
	}
	total := active + idle
	if total <= 0 {
		return 0
	}
	return int((active * 100) / total)
}

func dayActiveIdle(stats store.DayStats) (active, idle int64) {
	for _, a := range stats.Apps {
		active += a.ActiveSeconds
		idle += a.IdleSeconds
	}
	if active+idle == 0 {
		for _, h := range stats.Hours {
			active += h.ActiveSeconds
			idle += h.IdleSeconds
		}
	}
	return
}

func formatHumanDay(day string) string {
	t, err := time.ParseInLocation("2006-01-02", day, time.Local)
	if err != nil {
		return day
	}
	if i18n.Get() == i18n.EN {
		return t.Format("Mon, Jan 2")
	}
	wd := []string{"вс", "пн", "вт", "ср", "чт", "пт", "сб"}
	months := []string{"", "янв", "фев", "мар", "апр", "май", "июн", "июл", "авг", "сен", "окт", "ноя", "дек"}
	return fmt.Sprintf("%s, %d %s", wd[int(t.Weekday())], t.Day(), months[int(t.Month())])
}

func (ui *AppUI) buildWeekStrip(anchorDay string) fyne.CanvasObject {
	anchor, err := time.ParseInLocation("2006-01-02", anchorDay, time.Local)
	if err != nil {
		anchor = time.Now()
	}
	// Monday-start week containing anchor.
	wd := int(anchor.Weekday())
	if wd == 0 {
		wd = 7
	}
	monday := anchor.AddDate(0, 0, -(wd - 1))
	dark := ui.themeDark()

	cells := make([]fyne.CanvasObject, 0, 7)
	var maxActive int64 = 1
	type dayCell struct {
		day    string
		active int64
	}
	days := make([]dayCell, 0, 7)
	for i := 0; i < 7; i++ {
		d := monday.AddDate(0, 0, i)
		ds := store.DayString(d)
		stats, _ := ui.store.GetDayStats(ui.ctx, ds)
		act, _ := dayActiveIdle(stats)
		days = append(days, dayCell{day: ds, active: act})
		if act > maxActive {
			maxActive = act
		}
	}

	for _, dc := range days {
		dc := dc
		h := float32(4)
		if dc.active > 0 {
			h = 4 + float32(dc.active)/float32(maxActive)*28
		}
		bar := canvas.NewRectangle(color.NRGBA{R: 0x4A, G: 0x6F, B: 0xA5, A: 0xAA})
		if dc.day == anchorDay {
			bar.FillColor = color.NRGBA{R: 0x4A, G: 0x6F, B: 0xA5, A: 0xFF}
		} else if dc.active == 0 {
			bar.FillColor = color.NRGBA{R: 0x90, G: 0x9A, B: 0xA7, A: 0x44}
		}
		bar.CornerRadius = 3
		bar.SetMinSize(fyne.NewSize(18, h))
		slot := canvas.NewRectangle(color.NRGBA{})
		slot.SetMinSize(fyne.NewSize(22, 36))
		stacked := container.NewBorder(nil, bar, nil, nil, slot)
		lbl := canvas.NewText(weekdayLetter(dc.day), mutedText(dark))
		lbl.TextSize = 10
		col := container.NewVBox(container.NewCenter(lbl), stacked)
		cells = append(cells, newInteractiveWrap(col, func() {
			ui.day = dc.day
			ui.showPage("today")
		}, nil, nil))
	}

	title := canvas.NewText(i18n.T("week"), mutedText(dark))
	title.TextSize = 11
	return container.NewVBox(title, container.NewHBox(cells...))
}

func weekdayLetter(day string) string {
	t, err := time.ParseInLocation("2006-01-02", day, time.Local)
	if err != nil {
		return "?"
	}
	if i18n.Get() == i18n.EN {
		return t.Format("Mon")[:1]
	}
	letters := []string{"в", "п", "в", "с", "ч", "п", "с"}
	return letters[int(t.Weekday())]
}

func (ui *AppUI) buildDayMetrics(stats store.DayStats) fyne.CanvasObject {
	dark := ui.themeDark()
	active, idle := dayActiveIdle(stats)
	focus := dayFocusPercent(stats)
	row := container.NewHBox(
		metricPill(i18n.T("active"), fmtDuration(active), dark),
		metricPill(i18n.T("idle"), fmtDuration(idle), dark),
		metricPill(i18n.T("focus"), fmt.Sprintf("%d%%", focus), dark),
	)
	return row
}

func metricPill(label, value string, dark bool) fyne.CanvasObject {
	bg := canvas.NewRectangle(color.NRGBA{})
	if dark {
		bg.FillColor = color.NRGBA{R: 0xFF, G: 0xFF, B: 0xFF, A: 0x0C}
	} else {
		bg.FillColor = color.NRGBA{R: 0x1F, G: 0x29, B: 0x37, A: 0x0A}
	}
	bg.CornerRadius = 8
	l := canvas.NewText(label, mutedText(dark))
	l.TextSize = 10
	v := canvas.NewText(value, color.NRGBA{R: 0xE8, G: 0xEC, B: 0xF1, A: 0xFF})
	if !dark {
		v.Color = color.NRGBA{R: 0x1F, G: 0x29, B: 0x37, A: 0xFF}
	}
	v.TextSize = 13
	v.TextStyle = fyne.TextStyle{Bold: true}
	inner := container.New(layout.NewCustomPaddedLayout(6, 6, 10, 10), container.NewVBox(l, v))
	return container.NewStack(bg, inner)
}
