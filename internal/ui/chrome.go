package ui

import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/widget"
)

// softPanel wraps content in a rounded surface so pages don't look like bare widgets.
func softPanel(dark bool, content fyne.CanvasObject) fyne.CanvasObject {
	bg := canvas.NewRectangle(panelFill(dark))
	bg.CornerRadius = 12
	bg.StrokeWidth = 1
	if dark {
		bg.StrokeColor = color.NRGBA{R: 0xFF, G: 0xFF, B: 0xFF, A: 0x10}
	} else {
		bg.StrokeColor = color.NRGBA{R: 0x1F, G: 0x29, B: 0x37, A: 0x10}
	}
	return container.NewStack(bg, container.NewPadded(content))
}

// softPanelCompact is like softPanel but with tighter padding (today header/timeline).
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

func softChipButton(label string, tapped func()) *widget.Button {
	b := widget.NewButton(label, tapped)
	b.Importance = widget.MediumImportance
	return b
}

func toolButton(label string, tapped func()) *widget.Button {
	b := widget.NewButton(label, tapped)
	b.Importance = widget.LowImportance
	return b
}

func sectionTitle(text string) *widget.Label {
	l := widget.NewLabelWithStyle(text, fyne.TextAlignLeading, fyne.TextStyle{Bold: true})
	l.TextStyle = fyne.TextStyle{Bold: true}
	return l
}

func captionLabel(text string) *widget.Label {
	l := widget.NewLabel(text)
	l.Importance = widget.LowImportance
	l.TextStyle = fyne.TextStyle{Italic: false}
	return l
}

func navButton(label string, active bool, tapped func()) *widget.Button {
	b := widget.NewButton(label, tapped)
	if active {
		b.Importance = widget.HighImportance
	} else {
		b.Importance = widget.LowImportance
	}
	return b
}

func iconToolButton(res fyne.Resource, tapped func()) *widget.Button {
	b := widget.NewButtonWithIcon("", res, tapped)
	b.Importance = widget.LowImportance
	return b
}

// compactHint is a single-line caption without Label chrome (no huge min height).
func compactHint(text string, dark bool) *canvas.Text {
	t := canvas.NewText(text, mutedText(dark))
	t.TextSize = 11
	return t
}

// tightVBox stacks children vertically with a fixed gap (ignores theme padding).
type tightVBox struct {
	gap float32
}

func (t *tightVBox) MinSize(objects []fyne.CanvasObject) fyne.Size {
	var w, h float32
	for i, o := range objects {
		if o == nil || !o.Visible() {
			continue
		}
		m := o.MinSize()
		if m.Width > w {
			w = m.Width
		}
		h += m.Height
		if i > 0 {
			h += t.gap
		}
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
