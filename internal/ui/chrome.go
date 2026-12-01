package ui

import (
	"fmt"
	"image/color"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/widget"
)

// softPanel wraps content in a rounded surface (use sparingly — prefer flat sections).
func softPanel(dark bool, content fyne.CanvasObject) fyne.CanvasObject {
	bg := canvas.NewRectangle(panelFill(dark))
	bg.CornerRadius = 10
	bg.StrokeWidth = 1
	if dark {
		bg.StrokeColor = color.NRGBA{R: 0xFF, G: 0xFF, B: 0xFF, A: 0x12}
	} else {
		bg.StrokeColor = color.NRGBA{R: 0x1F, G: 0x29, B: 0x37, A: 0x12}
	}
	inner := container.New(layout.NewCustomPaddedLayout(10, 10, 12, 12), content)
	return container.NewStack(bg, inner)
}

func softPanelCompact(dark bool, content fyne.CanvasObject) fyne.CanvasObject {
	bg := canvas.NewRectangle(panelFill(dark))
	bg.CornerRadius = 10
	bg.StrokeWidth = 1
	if dark {
		bg.StrokeColor = color.NRGBA{R: 0xFF, G: 0xFF, B: 0xFF, A: 0x10}
	} else {
		bg.StrokeColor = color.NRGBA{R: 0x1F, G: 0x29, B: 0x37, A: 0x10}
	}
	inner := container.New(layout.NewCustomPaddedLayout(6, 6, 8, 8), content)
	return container.NewStack(bg, inner)
}

func toolButton(label string, tapped func()) *widget.Button {
	b := widget.NewButton(label, tapped)
	b.Importance = widget.LowImportance
	return b
}

func softChipButton(label string, tapped func()) *widget.Button {
	b := widget.NewButton(label, tapped)
	b.Importance = widget.MediumImportance
	return b
}

func sectionTitle(text string) *widget.Label {
	return widget.NewLabelWithStyle(text, fyne.TextAlignLeading, fyne.TextStyle{Bold: true})
}

func captionLabel(text string) *widget.Label {
	l := widget.NewLabel(text)
	l.Importance = widget.LowImportance
	return l
}

func compactHint(text string, dark bool) *canvas.Text {
	t := canvas.NewText(text, mutedText(dark))
	t.TextSize = 11
	return t
}

func hairline(dark bool) fyne.CanvasObject {
	r := canvas.NewRectangle(color.NRGBA{})
	if dark {
		r.FillColor = color.NRGBA{R: 0xFF, G: 0xFF, B: 0xFF, A: 0x14}
	} else {
		r.FillColor = color.NRGBA{R: 0x1F, G: 0x29, B: 0x37, A: 0x14}
	}
	r.SetMinSize(fyne.NewSize(1, 1))
	return r
}

func emptyState(dark bool, title, body string) fyne.CanvasObject {
	t := canvas.NewText(title, mutedText(dark))
	t.TextSize = 14
	t.TextStyle = fyne.TextStyle{Bold: true}
	b := canvas.NewText(body, mutedText(dark))
	b.TextSize = 12
	return container.NewCenter(container.NewVBox(t, b))
}

type tightVBox struct {
	gap float32
}

func (t *tightVBox) MinSize(objects []fyne.CanvasObject) fyne.Size {
	var w, h float32
	n := 0
	for _, o := range objects {
		if o == nil || !o.Visible() {
			continue
		}
		m := o.MinSize()
		if m.Width > w {
			w = m.Width
		}
		h += m.Height
		n++
	}
	if n > 1 {
		h += t.gap * float32(n-1)
	}
	return fyne.NewSize(w, h)
}

func (t *tightVBox) Layout(objects []fyne.CanvasObject, size fyne.Size) {
	y := float32(0)
	first := true
	for _, o := range objects {
		if o == nil || !o.Visible() {
			continue
		}
		if !first {
			y += t.gap
		}
		first = false
		m := o.MinSize()
		o.Move(fyne.NewPos(0, y))
		o.Resize(fyne.NewSize(size.Width, m.Height))
		y += m.Height
	}
}

func navRow(label string, active, dark bool, tapped func()) fyne.CanvasObject {
	bg := canvas.NewRectangle(color.NRGBA{})
	bg.CornerRadius = 8
	if active {
		bg.FillColor = color.NRGBA{R: 0x4A, G: 0x6F, B: 0xA5, A: 0x33}
	}
	txtCol := color.NRGBA{R: 0xE8, G: 0xEC, B: 0xF1, A: 0xFF}
	if !dark {
		txtCol = color.NRGBA{R: 0x1F, G: 0x29, B: 0x37, A: 0xFF}
	}
	if !active {
		txtCol.A = 0xAA
	}
	txt := canvas.NewText(label, txtCol)
	txt.TextSize = 13
	if active {
		txt.TextStyle = fyne.TextStyle{Bold: true}
	}
	pad := container.New(layout.NewCustomPaddedLayout(8, 8, 12, 12), txt)
	stack := container.NewStack(bg, pad)
	return newInteractiveWrap(stack, tapped, nil, func(on bool) {
		if active {
			return
		}
		if on {
			if dark {
				bg.FillColor = color.NRGBA{R: 0xFF, G: 0xFF, B: 0xFF, A: 0x10}
			} else {
				bg.FillColor = color.NRGBA{R: 0x1F, G: 0x29, B: 0x37, A: 0x0C}
			}
		} else {
			bg.FillColor = color.NRGBA{}
		}
		bg.Refresh()
	})
}

func markerChip(label, hex string) fyne.CanvasObject {
	c := parseHexColor(hex, color.NRGBA{R: 0x6B, G: 0x72, B: 0x80, A: 0xFF})
	bg := canvas.NewRectangle(color.NRGBA{R: c.R, G: c.G, B: c.B, A: 0x40})
	bg.CornerRadius = 6
	txt := canvas.NewText(label, c)
	txt.TextSize = 11
	txt.TextStyle = fyne.TextStyle{Bold: true}
	inner := container.New(layout.NewCustomPaddedLayout(2, 2, 6, 6), txt)
	return container.NewStack(bg, inner)
}

func parseHexColor(hex string, fallback color.NRGBA) color.NRGBA {
	hex = strings.TrimPrefix(strings.TrimSpace(hex), "#")
	if len(hex) != 6 {
		return fallback
	}
	var r, g, b int
	if _, err := fmt.Sscanf(hex, "%02x%02x%02x", &r, &g, &b); err != nil {
		return fallback
	}
	return color.NRGBA{R: uint8(r), G: uint8(g), B: uint8(b), A: 0xFF}
}
