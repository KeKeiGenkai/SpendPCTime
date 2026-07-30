package ui

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/widget"
)

// secondaryWrap fires on right-click / secondary tap.
type secondaryWrap struct {
	widget.BaseWidget
	content     fyne.CanvasObject
	onSecondary func(*fyne.PointEvent)
}

func newSecondaryWrap(content fyne.CanvasObject, onSecondary func(*fyne.PointEvent)) *secondaryWrap {
	w := &secondaryWrap{content: content, onSecondary: onSecondary}
	w.ExtendBaseWidget(w)
	return w
}

func (w *secondaryWrap) CreateRenderer() fyne.WidgetRenderer {
	return widget.NewSimpleRenderer(w.content)
}

func (w *secondaryWrap) TappedSecondary(e *fyne.PointEvent) {
	if w.onSecondary != nil {
		w.onSecondary(e)
	}
}

func (w *secondaryWrap) MinSize() fyne.Size {
	if w.content == nil {
		return fyne.NewSize(1, 1)
	}
	return w.content.MinSize()
}

var _ fyne.SecondaryTappable = (*secondaryWrap)(nil)

// interactiveWrap adds tap/right-click/hover handlers around any content.
type interactiveWrap struct {
	widget.BaseWidget
	content     fyne.CanvasObject
	onTap       func()
	onSecondary func(*fyne.PointEvent)
	onHover     func(bool)
}

func newInteractiveWrap(content fyne.CanvasObject, onTap func(), onSecondary func(*fyne.PointEvent), onHover func(bool)) *interactiveWrap {
	w := &interactiveWrap{
		content:     content,
		onTap:       onTap,
		onSecondary: onSecondary,
		onHover:     onHover,
	}
	w.ExtendBaseWidget(w)
	return w
}

func (w *interactiveWrap) CreateRenderer() fyne.WidgetRenderer {
	return widget.NewSimpleRenderer(w.content)
}

func (w *interactiveWrap) Tapped(*fyne.PointEvent) {
	if w.onTap != nil {
		w.onTap()
	}
}

func (w *interactiveWrap) TappedSecondary(e *fyne.PointEvent) {
	if w.onSecondary != nil {
		w.onSecondary(e)
	}
}

func (w *interactiveWrap) MouseIn(*desktop.MouseEvent) {
	if w.onHover != nil {
		w.onHover(true)
	}
}

func (w *interactiveWrap) MouseMoved(*desktop.MouseEvent) {}

func (w *interactiveWrap) MouseOut() {
	if w.onHover != nil {
		w.onHover(false)
	}
}

func (w *interactiveWrap) MinSize() fyne.Size {
	if w.content == nil {
		return fyne.NewSize(1, 1)
	}
	return w.content.MinSize()
}

var _ fyne.Tappable = (*interactiveWrap)(nil)
var _ fyne.SecondaryTappable = (*interactiveWrap)(nil)
var _ desktop.Hoverable = (*interactiveWrap)(nil)
