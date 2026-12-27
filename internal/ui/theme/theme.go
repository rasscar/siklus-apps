// Package theme mengimplementasikan design system "Serene Minimalism" dari SIKLUS
// sebagai Fyne custom theme yang faithful terhadap spesifikasi DESIGN.md.
package theme

import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/theme"

	"github.com/siklus/app/assets"
)

// --- Palet Warna SIKLUS (dari DESIGN.md) ---

var (
	// Structural Neutrals
	ColorCanvas         = color.NRGBA{R: 0xFA, G: 0xF8, B: 0xF5, A: 0xFF} // #FAF8F5
	ColorSurface        = color.NRGBA{R: 0xFF, G: 0xFF, B: 0xFF, A: 0xFF} // #FFFFFF
	ColorSubtle         = color.NRGBA{R: 0xF2, G: 0xED, B: 0xE8, A: 0xFF} // #F2EDE8
	ColorBorderHairline = color.NRGBA{R: 0xE6, G: 0xDF, B: 0xD9, A: 0xFF} // #E6DFD9
	ColorTransparent    = color.NRGBA{R: 0x00, G: 0x00, B: 0x00, A: 0x00}

	// Text
	ColorTextPrimary   = color.NRGBA{R: 0x33, G: 0x2F, B: 0x2E, A: 0xFF} // #332F2E
	ColorTextSecondary = color.NRGBA{R: 0x6E, G: 0x67, B: 0x64, A: 0xFF} // #6E6764
	ColorTextMuted     = color.NRGBA{R: 0xA3, G: 0x9B, B: 0x97, A: 0xFF} // #A39B97

	// Rose (Menstruasi/Siklus)
	ColorRose     = color.NRGBA{R: 0xC8, G: 0x8A, B: 0x90, A: 0xFF} // #C88A90
	ColorRoseDark = color.NRGBA{R: 0xA8, G: 0x6B, B: 0x72, A: 0xFF} // #A86B72
	ColorRoseTint = color.NRGBA{R: 0xF9, G: 0xEF, B: 0xF0, A: 0xFF} // #F9EFF0

	// Sage (Kehamilan/Subur)
	ColorSage     = color.NRGBA{R: 0x85, G: 0xA3, B: 0x92, A: 0xFF} // #85A392
	ColorSageDark = color.NRGBA{R: 0x5E, G: 0x7D, B: 0x6C, A: 0xFF} // #5E7D6C
	ColorSageTint = color.NRGBA{R: 0xEF, G: 0xF5, B: 0xF1, A: 0xFF} // #EFF5F1

	// Lavender (Mood/AI/Sleep)
	ColorLavender     = color.NRGBA{R: 0x9B, G: 0x92, B: 0xB3, A: 0xFF} // #9B92B3
	ColorLavenderDark = color.NRGBA{R: 0x5A, G: 0x52, B: 0x70, A: 0xFF} // #5A5270
	ColorLavenderTint = color.NRGBA{R: 0xF3, G: 0xF1, B: 0xF7, A: 0xFF} // #F3F1F7

	// Oat / Warning
	ColorOatTint   = color.NRGBA{R: 0xFB, G: 0xF4, B: 0xEA, A: 0xFF} // #FBF4EA
	ColorOatBorder = color.NRGBA{R: 0xEF, G: 0xE3, B: 0xCF, A: 0xFF} // #EFE3CF
	ColorOatText   = color.NRGBA{R: 0x7D, G: 0x5B, B: 0x29, A: 0xFF} // #7D5B29

	// Twilight / Sleep Mode
	ColorTwilight       = color.NRGBA{R: 0x16, G: 0x14, B: 0x26, A: 0xFF} // #161426
	ColorTwilightCard   = color.NRGBA{R: 0x23, G: 0x20, B: 0x38, A: 0xFF} // #232038
	ColorTwilightText   = color.NRGBA{R: 0xEA, G: 0xE6, B: 0xF2, A: 0xFF} // #EAE6F2
	ColorTwilightAccent = color.NRGBA{R: 0xB8, G: 0xAE, B: 0xD4, A: 0xFF} // #B8AED4

	// Semantic
	ColorSemanticSuccess   = color.NRGBA{R: 0x6B, G: 0x94, B: 0x7E, A: 0xFF} // #6B947E
	ColorSemanticWarning   = color.NRGBA{R: 0xC4, G: 0x96, B: 0x5A, A: 0xFF} // #C4965A
	ColorSemanticError     = color.NRGBA{R: 0xC2, G: 0x6B, B: 0x67, A: 0xFF} // #C26B67
	ColorSemanticErrorTint = color.NRGBA{R: 0xFC, G: 0xF0, B: 0xEF, A: 0xFF} // #FCF0EF
	ColorSemanticInfo      = color.NRGBA{R: 0x74, G: 0x8F, B: 0xA6, A: 0xFF} // #748FA6
)

// SiklusTheme mengimplementasikan fyne.Theme dengan Serene Minimalism
type SiklusTheme struct {
	isSleepMode bool
}

// New membuat instance SiklusTheme baru
func New() fyne.Theme {
	return &SiklusTheme{}
}

// NewSleepMode membuat tema khusus Twilight Sleep Mode
func NewSleepMode() fyne.Theme {
	return &SiklusTheme{isSleepMode: true}
}

// Color mengimplementasikan fyne.Theme
func (t *SiklusTheme) Color(name fyne.ThemeColorName, variant fyne.ThemeVariant) color.Color {
	if t.isSleepMode {
		return t.sleepColor(name)
	}
	return t.normalColor(name)
}

func (t *SiklusTheme) normalColor(name fyne.ThemeColorName) color.Color {
	switch name {
	case theme.ColorNameBackground:
		return ColorCanvas
	case theme.ColorNameForeground:
		return ColorTextPrimary
	case theme.ColorNamePrimary:
		return ColorRose
	case theme.ColorNameHover:
		return ColorRoseTint
	case theme.ColorNameFocus:
		return ColorTransparent
	case theme.ColorNamePlaceHolder:
		return ColorTextMuted
	case theme.ColorNameDisabled:
		return ColorTextMuted
	case theme.ColorNameError:
		return ColorSemanticError
	case theme.ColorNameSuccess:
		return ColorSemanticSuccess
	case theme.ColorNameWarning:
		return ColorSemanticWarning
	case theme.ColorNameButton:
		return ColorSubtle
	case theme.ColorNameInputBackground:
		return ColorTransparent
	case theme.ColorNameInputBorder:
		return ColorTransparent
	case theme.ColorNameScrollBar:
		return ColorBorderHairline
	case theme.ColorNameSeparator:
		return ColorBorderHairline
	case theme.ColorNameShadow:
		return ColorTransparent
	case theme.ColorNameOverlayBackground:
		return ColorSurface
	case theme.ColorNameSelection:
		return ColorRoseTint
	default:
		return theme.DefaultTheme().Color(name, theme.VariantLight)
	}
}

func (t *SiklusTheme) sleepColor(name fyne.ThemeColorName) color.Color {
	switch name {
	case theme.ColorNameBackground:
		return ColorTwilight
	case theme.ColorNameForeground:
		return ColorTwilightText
	case theme.ColorNamePrimary:
		return ColorTwilightAccent
	case theme.ColorNameHover:
		return ColorTwilightCard
	case theme.ColorNameInputBackground:
		return ColorTransparent
	case theme.ColorNameInputBorder:
		return ColorTransparent
	case theme.ColorNameOverlayBackground:
		return ColorTwilightCard
	default:
		return t.normalColor(name)
	}
}

// Font mengimplementasikan fyne.Theme dengan Plus Jakarta Sans tertanam
func (t *SiklusTheme) Font(style fyne.TextStyle) fyne.Resource {
	if style.Bold {
		return assets.FontSemiBold
	}
	return assets.FontRegular
}

// Icon mengimplementasikan fyne.Theme
func (t *SiklusTheme) Icon(name fyne.ThemeIconName) fyne.Resource {
	return theme.DefaultTheme().Icon(name)
}

// Size mengimplementasikan fyne.Theme
func (t *SiklusTheme) Size(name fyne.ThemeSizeName) float32 {
	switch name {
	case theme.SizeNameText:
		return 15
	case theme.SizeNameHeadingText:
		return 24
	case theme.SizeNameSubHeadingText:
		return 18
	case theme.SizeNameCaptionText:
		return 12
	case theme.SizeNamePadding:
		return 10
	case theme.SizeNameInnerPadding:
		return 6
	case theme.SizeNameScrollBar:
		return 3
	case theme.SizeNameScrollBarSmall:
		return 2
	case theme.SizeNameSeparatorThickness:
		return 1
	case theme.SizeNameInputRadius:
		return 14
	case theme.SizeNameInputBorder:
		return 0
	case theme.SizeNameSelectionRadius:
		return 14
	default:
		return theme.DefaultTheme().Size(name)
	}
}
