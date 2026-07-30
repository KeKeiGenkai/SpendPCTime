package assets

import (
	_ "embed"

	"fyne.io/fyne/v2"
)

//go:embed icon.svg
var IconSVG []byte

// AppIcon is the SpendPCTime brand icon (window, tray, etc.).
var AppIcon = fyne.NewStaticResource("icon.svg", IconSVG)
