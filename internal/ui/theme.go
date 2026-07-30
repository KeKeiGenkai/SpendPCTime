package ui

import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/theme"
)

// Soft slate product look — calm desktop chrome, not default Fyne gray.
type notionTheme struct {
	fyne.Theme
	dark bool
}

func newNotionTheme(dark bool) fyne.Theme {
	return &notionTheme{Theme: theme.DefaultTheme(), dark: dark}
}

func (t *notionTheme) Color(name fyne.ThemeColorName, variant fyne.ThemeVariant) color.Color {
	if t.dark {
		variant = theme.VariantDark
	} else {
		variant = theme.VariantLight
	}

	switch name {
	case theme.ColorNameBackground:
		if t.dark {
			return color.NRGBA{R: 0x14, G: 0x16, B: 0x1A, A: 0xff}
		}
		return color.NRGBA{R: 0xF4, G: 0xF6, B: 0xF8, A: 0xff}
	case theme.ColorNameOverlayBackground:
		if t.dark {
			return color.NRGBA{R: 0x1C, G: 0x20, B: 0x26, A: 0xf5}
		}
		return color.NRGBA{R: 0xFF, G: 0xFF, B: 0xFF, A: 0xf5}
	case theme.ColorNameMenuBackground:
		if t.dark {
			return color.NRGBA{R: 0x1E, G: 0x23, B: 0x2A, A: 0xff}
		}
		return color.NRGBA{R: 0xFF, G: 0xFF, B: 0xFF, A: 0xff}
	case theme.ColorNameButton:
		if t.dark {
			return color.NRGBA{R: 0x27, G: 0x2D, B: 0x36, A: 0xff}
		}
		return color.NRGBA{R: 0xE8, G: 0xEC, B: 0xF1, A: 0xff}
	case theme.ColorNameDisabledButton:
		if t.dark {
			return color.NRGBA{R: 0x1A, G: 0x1E, B: 0x24, A: 0xff}
		}
		return color.NRGBA{R: 0xEE, G: 0xF1, B: 0xF4, A: 0xff}
	case theme.ColorNamePrimary:
		// Neutral steel blue — no teal accent.
		return color.NRGBA{R: 0x4A, G: 0x6F, B: 0xA5, A: 0xff}
	case theme.ColorNameForeground:
		if t.dark {
			return color.NRGBA{R: 0xE8, G: 0xEC, B: 0xF1, A: 0xff}
		}
		return color.NRGBA{R: 0x1F, G: 0x29, B: 0x37, A: 0xff}
	case theme.ColorNameDisabled:
		if t.dark {
			return color.NRGBA{R: 0xE8, G: 0xEC, B: 0xF1, A: 0x55}
		}
		return color.NRGBA{R: 0x1F, G: 0x29, B: 0x37, A: 0x55}
	case theme.ColorNamePlaceHolder:
		if t.dark {
			return color.NRGBA{R: 0xE8, G: 0xEC, B: 0xF1, A: 0x66}
		}
		return color.NRGBA{R: 0x1F, G: 0x29, B: 0x37, A: 0x66}
	case theme.ColorNameInputBackground:
		if t.dark {
			return color.NRGBA{R: 0x1A, G: 0x1E, B: 0x24, A: 0xff}
		}
		return color.NRGBA{R: 0xFF, G: 0xFF, B: 0xFF, A: 0xff}
	case theme.ColorNameInputBorder:
		if t.dark {
			return color.NRGBA{R: 0xFF, G: 0xFF, B: 0xFF, A: 0x18}
		}
		return color.NRGBA{R: 0x1F, G: 0x29, B: 0x37, A: 0x18}
	case theme.ColorNameHover:
		if t.dark {
			return color.NRGBA{R: 0x4A, G: 0x6F, B: 0xA5, A: 0x28}
		}
		return color.NRGBA{R: 0x4A, G: 0x6F, B: 0xA5, A: 0x1A}
	case theme.ColorNameFocus:
		return color.NRGBA{R: 0x4A, G: 0x6F, B: 0xA5, A: 0x55}
	case theme.ColorNamePressed:
		if t.dark {
			return color.NRGBA{R: 0x4A, G: 0x6F, B: 0xA5, A: 0x40}
		}
		return color.NRGBA{R: 0x4A, G: 0x6F, B: 0xA5, A: 0x28}
	case theme.ColorNameSelection:
		return color.NRGBA{R: 0x4A, G: 0x6F, B: 0xA5, A: 0x33}
	case theme.ColorNameSeparator:
		if t.dark {
			return color.NRGBA{R: 0xFF, G: 0xFF, B: 0xFF, A: 0x12}
		}
		return color.NRGBA{R: 0x1F, G: 0x29, B: 0x37, A: 0x12}
	case theme.ColorNameShadow:
		if t.dark {
			return color.NRGBA{R: 0x00, G: 0x00, B: 0x00, A: 0x66}
		}
		return color.NRGBA{R: 0x1F, G: 0x29, B: 0x37, A: 0x18}
	case theme.ColorNameScrollBar:
		if t.dark {
			return color.NRGBA{R: 0xFF, G: 0xFF, B: 0xFF, A: 0x22}
		}
		return color.NRGBA{R: 0x1F, G: 0x29, B: 0x37, A: 0x22}
	case theme.ColorNameHeaderBackground:
		if t.dark {
			return color.NRGBA{R: 0x18, G: 0x1C, B: 0x22, A: 0xff}
		}
		return color.NRGBA{R: 0xEE, G: 0xF2, B: 0xF6, A: 0xff}
	}
	return t.Theme.Color(name, variant)
}

func (t *notionTheme) Size(name fyne.ThemeSizeName) float32 {
	switch name {
	case theme.SizeNamePadding:
		return 10
	case theme.SizeNameInnerPadding:
		return 8
	case theme.SizeNameText:
		return 13
	case theme.SizeNameHeadingText:
		return 20
	case theme.SizeNameSubHeadingText:
		return 15
	case theme.SizeNameCaptionText:
		return 11
	case theme.SizeNameInputRadius:
		return 8
	case theme.SizeNameSelectionRadius:
		return 8
	case theme.SizeNameScrollBarRadius:
		return 6
	case theme.SizeNameScrollBarSmall:
		return 4
	case theme.SizeNameInlineIcon:
		return 18
	}
	return t.Theme.Size(name)
}

func panelFill(dark bool) color.Color {
	if dark {
		return color.NRGBA{R: 0x1C, G: 0x20, B: 0x26, A: 0xff}
	}
	return color.NRGBA{R: 0xFF, G: 0xFF, B: 0xFF, A: 0xff}
}

func sidebarFill(dark bool) color.Color {
	if dark {
		return color.NRGBA{R: 0x18, G: 0x1C, B: 0x22, A: 0xff}
	}
	return color.NRGBA{R: 0xEE, G: 0xF2, B: 0xF6, A: 0xff}
}

func mutedText(dark bool) color.Color {
	if dark {
		return color.NRGBA{R: 0xE8, G: 0xEC, B: 0xF1, A: 0x88}
	}
	return color.NRGBA{R: 0x1F, G: 0x29, B: 0x37, A: 0x88}
}

func (ui *AppUI) themeDark() bool {
	switch ui.settings.Theme {
	case "dark":
		return true
	case "light":
		return false
	default:
		return ui.fyneApp.Settings().ThemeVariant() == theme.VariantDark
	}
}
