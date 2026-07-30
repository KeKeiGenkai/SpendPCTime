package ui

import (
	"fmt"
	"time"

	"SpendPCTime/internal/i18n"
	"SpendPCTime/internal/store"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/widget"
)

func fmtDuration(sec int64) string {
	if sec < 0 {
		sec = 0
	}
	h := sec / 3600
	m := (sec % 3600) / 60
	if h > 0 {
		return fmt.Sprintf("%dh %dm", h, m)
	}
	if m > 0 {
		return fmt.Sprintf("%dm", m)
	}
	return fmt.Sprintf("%ds", sec)
}

func templateLabel(t store.MarkerTemplate) string {
	if i18n.Get() == i18n.EN {
		if t.LabelEN != "" {
			return t.LabelEN
		}
		return t.Label
	}
	if t.LabelRU != "" {
		return t.LabelRU
	}
	return t.Label
}

func fmtNote(n *store.Note) string {
	if n == nil {
		return "—"
	}
	mark := ""
	if n.Template != nil {
		mark = templateLabel(*n.Template)
	}
	if mark != "" && n.Comment != "" {
		return mark + " — " + n.Comment
	}
	if mark != "" {
		return mark
	}
	if n.Comment != "" {
		return n.Comment
	}
	return "—"
}

func todayString() string {
	return store.DayString(time.Now())
}

// borderRightAndCenter extracts right button and any center object from a Border row.
func borderRightAndCenter(row *fyne.Container) (*widget.Button, fyne.CanvasObject) {
	var btn *widget.Button
	var center fyne.CanvasObject
	for _, obj := range row.Objects {
		switch v := obj.(type) {
		case *widget.Button:
			btn = v
		default:
			if obj != nil {
				center = obj
			}
		}
	}
	return btn, center
}

func borderIconAndTexts(body *fyne.Container) (*widget.Icon, *fyne.Container) {
	var ico *widget.Icon
	var texts *fyne.Container
	for _, obj := range body.Objects {
		switch v := obj.(type) {
		case *widget.Icon:
			ico = v
		case *fyne.Container:
			texts = v
		}
	}
	return ico, texts
}
