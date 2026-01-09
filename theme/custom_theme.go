package theme

import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/theme"
)

type MyTheme struct{}

var _ fyne.Theme = (*MyTheme)(nil)

// Colors based on a "Slate" palette
var (
	colorBg      = color.RGBA{R: 0x1e, G: 0x29, B: 0x3b, A: 0xff} // Slate 800
	colorFg      = color.RGBA{R: 0xf8, G: 0xfa, B: 0xfc, A: 0xff} // Slate 50
	colorPrimary = color.RGBA{R: 0x3b, G: 0x82, B: 0xf6, A: 0xff} // Blue 500
	colorError   = color.RGBA{R: 0xef, G: 0x44, B: 0x44, A: 0xff} // Red 500
	colorSuccess = color.RGBA{R: 0x22, G: 0xc5, B: 0x5e, A: 0xff} // Green 500
)

func (m MyTheme) Color(name fyne.ThemeColorName, variant fyne.ThemeVariant) color.Color {
	switch name {
	case theme.ColorNameBackground:
		return colorBg
	case theme.ColorNameForeground:
		return colorFg
	case theme.ColorNamePrimary:
		return colorPrimary
	case theme.ColorNameError:
		return colorError
	case theme.ColorNameSuccess:
		return colorSuccess
	case theme.ColorNameButton:
		return color.RGBA{R: 0x33, G: 0x41, B: 0x55, A: 0xff} // Slate 700
	case theme.ColorNameInputBackground:
		return color.RGBA{R: 0x0f, G: 0x17, B: 0x2a, A: 0xff} // Slate 900
	}

	return theme.DefaultTheme().Color(name, variant)
}

func (m MyTheme) Icon(name fyne.ThemeIconName) fyne.Resource {
	return theme.DefaultTheme().Icon(name)
}

func (m MyTheme) Font(style fyne.TextStyle) fyne.Resource {
	return theme.DefaultTheme().Font(style)
}

func (m MyTheme) Size(name fyne.ThemeSizeName) float32 {
	if name == theme.SizeNameText {
		return 14 // Slightly larger text
	}
	if name == theme.SizeNamePadding {
		return 8 // More padding
	}
	return theme.DefaultTheme().Size(name)
}
