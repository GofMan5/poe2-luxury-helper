// Package ebiten implements a gorgeous, low-RAM, transparent click-through PoE2 overlay
// on top of Ebitengine v2 (purego on Windows, zero CGO).
package ebiten

import (
	"bytes"
	"image/color"
	"os"
	"path/filepath"

	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"golang.org/x/image/font/gofont/gomono"
	"golang.org/x/image/font/gofont/goregular"

	"github.com/gofman5/poe2-luxury-helper/internal/domain"
)

// Theme defines the PoE2 Luxury obsidian-and-gold design tokens.
type Theme struct {
	BgCard      color.RGBA
	BgHeader    color.RGBA
	BgRow       color.RGBA
	BgRowAlt    color.RGBA
	BgButton    color.RGBA
	BgButtonHov color.RGBA
	BgChip      color.RGBA
	BorderGold  color.RGBA
	BorderDim   color.RGBA
	AccentGold  color.RGBA
	AccentCyan  color.RGBA
	TextPrimary color.RGBA
	TextMuted   color.RGBA
	TextSuccess color.RGBA
	TextWarn    color.RGBA
	TextDanger  color.RGBA
	TextFire    color.RGBA
	TextCold    color.RGBA
	TextLight   color.RGBA
	TextChaos   color.RGBA

	FontTitle *text.GoTextFace
	FontBody  *text.GoTextFace
	FontSmall *text.GoTextFace
	FontMono  *text.GoTextFace
}

// NewTheme builds the luxury theme and loads crisp Windows Cyrillic+Latin fonts with gofont fallback.
func NewTheme(opacity float64) *Theme {
	if opacity <= 0.3 || opacity > 1.0 {
		opacity = 0.94
	}
	alpha := uint8(opacity * 255)
	headerAlpha := uint8(min(255, int(alpha)+8))

	uiSrc := loadFirstFont(
		[]string{
			winFont("seguisb.ttf"),
			winFont("segoeui.ttf"),
			winFont("arial.ttf"),
		},
		goregular.TTF,
	)
	monoSrc := loadFirstFont(
		[]string{
			winFont("consola.ttf"),
			winFont("lucon.ttf"),
		},
		gomono.TTF,
	)

	return &Theme{
		BgCard:      color.RGBA{R: 14, G: 13, B: 12, A: alpha},
		BgHeader:    color.RGBA{R: 26, G: 22, B: 18, A: headerAlpha},
		BgRow:       color.RGBA{R: 24, G: 22, B: 19, A: 215},
		BgRowAlt:    color.RGBA{R: 31, G: 28, B: 23, A: 220},
		BgButton:    color.RGBA{R: 40, G: 34, B: 26, A: 240},
		BgButtonHov: color.RGBA{R: 68, G: 55, B: 36, A: 250},
		BgChip:      color.RGBA{R: 36, G: 32, B: 26, A: 230},
		BorderGold:  color.RGBA{R: 200, G: 162, B: 95, A: 220},
		BorderDim:   color.RGBA{R: 110, G: 90, B: 56, A: 160},
		AccentGold:  color.RGBA{R: 222, G: 182, B: 108, A: 255},
		AccentCyan:  color.RGBA{R: 92, G: 204, B: 200, A: 255},
		TextPrimary: color.RGBA{R: 234, G: 227, B: 210, A: 255},
		TextMuted:   color.RGBA{R: 148, G: 140, B: 126, A: 255},
		TextSuccess: color.RGBA{R: 102, G: 214, B: 140, A: 255},
		TextWarn:    color.RGBA{R: 242, G: 194, B: 82, A: 255},
		TextDanger:  color.RGBA{R: 235, G: 96, B: 88, A: 255},
		TextFire:    color.RGBA{R: 235, G: 124, B: 74, A: 255},
		TextCold:    color.RGBA{R: 114, G: 194, B: 242, A: 255},
		TextLight:   color.RGBA{R: 245, G: 224, B: 112, A: 255},
		TextChaos:   color.RGBA{R: 204, G: 118, B: 230, A: 255},
		FontTitle:   &text.GoTextFace{Source: uiSrc, Size: 15},
		FontBody:    &text.GoTextFace{Source: uiSrc, Size: 12.5},
		FontSmall:   &text.GoTextFace{Source: uiSrc, Size: 10.5},
		FontMono:    &text.GoTextFace{Source: monoSrc, Size: 12},
	}
}

// RarityColor returns authentic Path of Exile 2 item rarity accent colors.
func (t *Theme) RarityColor(r domain.Rarity) color.RGBA {
	switch r {
	case domain.RarityMagic:
		return color.RGBA{R: 136, G: 136, B: 255, A: 255}
	case domain.RarityRare:
		return color.RGBA{R: 255, G: 255, B: 119, A: 255}
	case domain.RarityUnique:
		return color.RGBA{R: 195, G: 110, B: 46, A: 255}
	case domain.RarityCurrency:
		return color.RGBA{R: 192, G: 174, B: 134, A: 255}
	case domain.RarityGem:
		return color.RGBA{R: 27, G: 182, B: 174, A: 255}
	default:
		return color.RGBA{R: 200, G: 200, B: 200, A: 255}
	}
}

// ToneColor maps semantic sheet/severity tones to palette colors.
func (t *Theme) ToneColor(tone string) color.RGBA {
	switch tone {
	case "gold":
		return t.AccentGold
	case "fire":
		return t.TextFire
	case "cold":
		return t.TextCold
	case "lightning":
		return t.TextLight
	case "chaos":
		return t.TextChaos
	case "danger":
		return t.TextDanger
	case "warn":
		return t.TextWarn
	case "good", "success":
		return t.TextSuccess
	default:
		return t.TextMuted
	}
}

func winFont(name string) string {
	dir := os.Getenv("WINDIR")
	if dir == "" {
		dir = `C:\Windows`
	}
	return filepath.Join(dir, "Fonts", name)
}

func loadFirstFont(paths []string, fallback []byte) *text.GoTextFaceSource {
	for _, p := range paths {
		if data, err := os.ReadFile(p); err == nil { //nolint:gosec // hardcoded Windows Fonts directory lookup
			if src, err2 := text.NewGoTextFaceSource(bytes.NewReader(data)); err2 == nil {
				return src
			}
		}
	}
	src, _ := text.NewGoTextFaceSource(bytes.NewReader(fallback))
	return src
}
