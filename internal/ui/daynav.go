package ui

import (
	"fmt"
	"image/color"
	"time"

	"SpendPCTime/internal/i18n"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/widget"
)

// dayNavBar: ← date(calendar) →  only days that have usage history.
func (ui *AppUI) buildDayNavBar(daysWithData []string) fyne.CanvasObject {
	daySet := map[string]struct{}{}
	for _, d := range daysWithData {
		daySet[d] = struct{}{}
	}
	if _, ok := daySet[ui.day]; !ok && ui.day != "" {
		// Allow viewing today even before data lands.
		if ui.day == todayString() {
			daysWithData = append(append([]string{}, daysWithData...), ui.day)
			daySet[ui.day] = struct{}{}
		}
	}

	prev, next := neighborDay(daysWithData, ui.day, -1), neighborDay(daysWithData, ui.day, +1)

	dateBtn := softChipButton(formatHumanDay(ui.day), nil)
	dateBtn.OnTapped = func() {
		ui.showDayCalendarPopup(dateBtn, daySet)
	}

	prevBtn := toolButton("←", func() {
		if prev == "" {
			return
		}
		ui.day = prev
		ui.showPage("today")
	})
	nextBtn := toolButton("→", func() {
		if next == "" {
			return
		}
		ui.day = next
		ui.showPage("today")
	})
	if prev == "" {
		prevBtn.Disable()
	}
	if next == "" {
		nextBtn.Disable()
	}

	title := sectionTitle("")
	if ui.day == todayString() {
		title.SetText(i18n.T("today"))
	} else {
		title.SetText(formatHumanDay(ui.day))
	}
	return container.NewHBox(title, prevBtn, dateBtn, nextBtn)
}

func neighborDay(days []string, current string, dir int) string {
	if len(days) == 0 {
		return ""
	}
	idx := -1
	for i, d := range days {
		if d == current {
			idx = i
			break
		}
	}
	if idx < 0 {
		// Jump to nearest day in the requested direction.
		if dir < 0 {
			for i := len(days) - 1; i >= 0; i-- {
				if days[i] < current {
					return days[i]
				}
			}
			return ""
		}
		for i := 0; i < len(days); i++ {
			if days[i] > current {
				return days[i]
			}
		}
		return ""
	}
	j := idx + dir
	if j < 0 || j >= len(days) {
		return ""
	}
	return days[j]
}

func (ui *AppUI) showDayCalendarPopup(anchor fyne.CanvasObject, daySet map[string]struct{}) {
	month := time.Now()
	if t, err := time.ParseInLocation("2006-01-02", ui.day, time.Local); err == nil {
		month = t
	}
	month = time.Date(month.Year(), month.Month(), 1, 0, 0, 0, 0, time.Local)

	title := widget.NewLabelWithStyle(month.Format("January 2006"), fyne.TextAlignCenter, fyne.TextStyle{Bold: true})
	gridHost := container.NewStack()
	var pop *widget.PopUp

	rebuild := func() {
		title.SetText(formatMonthTitle(month))
		gridHost.Objects = []fyne.CanvasObject{ui.buildMonthGrid(month, daySet, func(day string) {
			ui.day = day
			if pop != nil {
				pop.Hide()
			}
			ui.showPage("today")
		})}
		gridHost.Refresh()
	}

	prevM := widget.NewButton("‹", func() {
		month = month.AddDate(0, -1, 0)
		rebuild()
	})
	nextM := widget.NewButton("›", func() {
		month = month.AddDate(0, 1, 0)
		rebuild()
	})
	prevM.Importance = widget.LowImportance
	nextM.Importance = widget.LowImportance

	rebuild()
	body := softPanel(ui.themeDark(), container.NewVBox(
		container.NewBorder(nil, nil, prevM, nextM, title),
		captionLabel(i18n.T("onlyDaysWithHistory")),
		gridHost,
	))
	pop = widget.NewPopUp(body, ui.win.Canvas())
	pos := anchor.Position().Add(fyne.NewPos(0, anchor.Size().Height+4))
	// Prefer absolute canvas position when available.
	if abs := fyne.CurrentApp().Driver().AbsolutePositionForObject(anchor); abs.X != 0 || abs.Y != 0 {
		pos = abs.Add(fyne.NewPos(0, anchor.Size().Height+4))
	}
	pop.ShowAtPosition(pos)
}

func formatMonthTitle(t time.Time) string {
	if i18n.Get() == i18n.EN {
		return t.Format("January 2006")
	}
	months := []string{"", "Январь", "Февраль", "Март", "Апрель", "Май", "Июнь", "Июль", "Август", "Сентябрь", "Октябрь", "Ноябрь", "Декабрь"}
	return fmt.Sprintf("%s %d", months[int(t.Month())], t.Year())
}

func (ui *AppUI) buildMonthGrid(month time.Time, daySet map[string]struct{}, onPick func(string)) fyne.CanvasObject {
	headers := []string{"Пн", "Вт", "Ср", "Чт", "Пт", "Сб", "Вс"}
	if i18n.Get() == i18n.EN {
		headers = []string{"Mo", "Tu", "We", "Th", "Fr", "Sa", "Su"}
	}
	cells := make([]fyne.CanvasObject, 0, 7+42)
	for _, h := range headers {
		lbl := widget.NewLabel(h)
		lbl.Alignment = fyne.TextAlignCenter
		lbl.Importance = widget.LowImportance
		cells = append(cells, lbl)
	}

	// Week starts Monday.
	first := time.Date(month.Year(), month.Month(), 1, 0, 0, 0, 0, time.Local)
	weekday := int(first.Weekday()) // Sunday=0
	if weekday == 0 {
		weekday = 7
	}
	startOffset := weekday - 1 // Monday=0

	for i := 0; i < startOffset; i++ {
		cells = append(cells, layout.NewSpacer())
	}

	daysInMonth := daysIn(month)
	for d := 1; d <= daysInMonth; d++ {
		dayStr := time.Date(month.Year(), month.Month(), d, 0, 0, 0, 0, time.Local).Format("2006-01-02")
		label := fmt.Sprintf("%d", d)
		_, has := daySet[dayStr]
		btn := widget.NewButton(label, nil)
		btn.Importance = widget.LowImportance
		if !has {
			btn.Disable()
			// Dim look via disabled state.
		} else {
			dayCopy := dayStr
			btn.OnTapped = func() { onPick(dayCopy) }
			if dayStr == ui.day {
				btn.Importance = widget.HighImportance
			}
		}
		cells = append(cells, btn)
	}

	// Fill remaining cells to complete weeks.
	for len(cells)%7 != 0 {
		cells = append(cells, layout.NewSpacer())
	}

	hint := canvas.NewText(i18n.T("grayNoData"), color.NRGBA{R: 0x9A, G: 0xA0, B: 0xA6, A: 0xFF})
	hint.TextSize = 11

	return container.NewVBox(container.NewGridWithColumns(7, cells...), hint)
}

func daysIn(month time.Time) int {
	return time.Date(month.Year(), month.Month()+1, 0, 0, 0, 0, 0, time.Local).Day()
}
