// Package ebiten implements a clean, low-RAM, transparent click-through PoE2 overlay
// on top of Ebitengine v2 (purego on Windows, zero CGO) styled in a modern Codex/ChatGPT dark-gray theme.
package ebiten

import (
	"bytes"
	"image/color"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"golang.org/x/image/font/gofont/gomono"
	"golang.org/x/image/font/gofont/goregular"

	"github.com/gofman5/poe2-luxury-helper/internal/domain"
)

// StyleConfig holds user-customizable appearance parameters.
type StyleConfig struct {
	Theme       string
	AccentColor string
	FontScale   float64
	UIScale     float64
	Opacity     float64
}

// AccentSwatch defines a selectable accent preset in the Settings panel.
type AccentSwatch struct {
	Name string
	Hex  string
}

// AccentSwatches are built-in modern accent colors shown in Settings.
var AccentSwatches = []AccentSwatch{
	{Name: "Emerald", Hex: "#10a37f"},
	{Name: "Silver", Hex: "#d4d4d8"},
	{Name: "Sky", Hex: "#60a5fa"},
	{Name: "Amber", Hex: "#f59e0b"},
	{Name: "Rose", Hex: "#f43f5e"},
	{Name: "Violet", Hex: "#a78bfa"},
}

// ThemeNames lists supported base themes in cycling order.
var ThemeNames = []string{"codex", "slate", "obsidian"}

// ClampStyle normalizes out-of-range style values to safe visual defaults.
func ClampStyle(cfg StyleConfig) StyleConfig {
	switch strings.ToLower(strings.TrimSpace(cfg.Theme)) {
	case "codex", "slate", "obsidian":
		cfg.Theme = strings.ToLower(strings.TrimSpace(cfg.Theme))
	default:
		cfg.Theme = "codex"
	}
	if _, ok := ParseHexColor(cfg.AccentColor); !ok {
		cfg.AccentColor = defaultAccentFor(cfg.Theme)
	}
	if cfg.FontScale < 0.85 || cfg.FontScale > 1.40 {
		cfg.FontScale = 1.0
	}
	if cfg.UIScale < 0.85 || cfg.UIScale > 1.35 {
		cfg.UIScale = 1.0
	}
	if cfg.Opacity < 0.55 || cfg.Opacity > 1.0 {
		cfg.Opacity = 0.94
	}
	return cfg
}

func defaultAccentFor(theme string) string {
	switch theme {
	case "slate":
		return "#38bdf8"
	case "obsidian":
		return "#deb66c"
	default:
		return "#10a37f"
	}
}

// ParseHexColor parses "#RRGGBB" or "RRGGBB" into an opaque color.RGBA.
func ParseHexColor(s string) (color.RGBA, bool) {
	hex := strings.TrimPrefix(strings.TrimSpace(s), "#")
	if len(hex) != 6 {
		return color.RGBA{}, false
	}
	v, err := strconv.ParseUint(hex, 16, 32)
	if err != nil {
		return color.RGBA{}, false
	}
	return color.RGBA{
		R: uint8((v >> 16) & 0xff),
		G: uint8((v >> 8) & 0xff),
		B: uint8(v & 0xff),
		A: 255,
	}, true
}

// Theme defines modern Codex/ChatGPT dark-gray design tokens with live scaling.
type Theme struct {
	Style StyleConfig

	BgCard       color.RGBA
	BgHeader     color.RGBA
	BgRow        color.RGBA
	BgRowAlt     color.RGBA
	BgButton     color.RGBA
	BgButtonHov  color.RGBA
	BgActiveFill color.RGBA
	BgChip       color.RGBA
	BorderGold   color.RGBA
	BorderDim    color.RGBA
	AccentGold   color.RGBA
	AccentCyan   color.RGBA
	TextPrimary  color.RGBA
	TextMuted    color.RGBA
	TextSuccess  color.RGBA
	TextWarn     color.RGBA
	TextDanger   color.RGBA
	TextFire     color.RGBA
	TextCold     color.RGBA
	TextLight    color.RGBA
	TextChaos    color.RGBA

	uiSrc     *text.GoTextFaceSource
	monoSrc   *text.GoTextFaceSource
	FontTitle *text.GoTextFace
	FontBody  *text.GoTextFace
	FontSmall *text.GoTextFace
	FontMono  *text.GoTextFace
}

// NewTheme builds the default Codex dark-gray theme with the given background opacity.
func NewTheme(opacity float64) *Theme {
	return NewThemeWithStyle(StyleConfig{
		Theme:   "codex",
		Opacity: opacity,
	})
}

// NewThemeWithStyle builds a themed overlay palette and loads crisp Cyrillic+Latin fonts.
func NewThemeWithStyle(cfg StyleConfig) *Theme {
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
	t := &Theme{uiSrc: uiSrc, monoSrc: monoSrc}
	t.ApplyStyle(cfg)
	return t
}

// ApplyStyle updates palette colors and font faces in place without reloading TTF files.
func (t *Theme) ApplyStyle(cfg StyleConfig) {
	cfg = ClampStyle(cfg)
	t.Style = cfg

	alpha := uint8(cfg.Opacity * 255)
	headerAlpha := uint8(min(255, int(alpha)+6))
	accent, _ := ParseHexColor(cfg.AccentColor)

	activeFill := color.RGBA{
		R: uint8(min(255, int(accent.R)/4+28)),
		G: uint8(min(255, int(accent.G)/4+28)),
		B: uint8(min(255, int(accent.B)/4+28)),
		A: 240,
	}

	switch cfg.Theme {
	case "obsidian":
		t.BgCard = color.RGBA{R: 16, G: 15, B: 14, A: alpha}
		t.BgHeader = color.RGBA{R: 25, G: 22, B: 19, A: headerAlpha}
		t.BgRow = color.RGBA{R: 24, G: 22, B: 20, A: 220}
		t.BgRowAlt = color.RGBA{R: 32, G: 29, B: 25, A: 228}
		t.BgButton = color.RGBA{R: 40, G: 35, B: 28, A: 240}
		t.BgButtonHov = color.RGBA{R: 58, G: 49, B: 38, A: 250}
		t.BgChip = color.RGBA{R: 36, G: 32, B: 27, A: 235}
		t.BorderDim = color.RGBA{R: 84, G: 72, B: 52, A: 185}
		t.TextPrimary = color.RGBA{R: 236, G: 230, B: 214, A: 255}
		t.TextMuted = color.RGBA{R: 158, G: 148, B: 132, A: 255}
	case "slate":
		t.BgCard = color.RGBA{R: 20, G: 22, B: 27, A: alpha}
		t.BgHeader = color.RGBA{R: 27, G: 31, B: 38, A: headerAlpha}
		t.BgRow = color.RGBA{R: 28, G: 31, B: 39, A: 225}
		t.BgRowAlt = color.RGBA{R: 36, G: 40, B: 50, A: 232}
		t.BgButton = color.RGBA{R: 42, G: 47, B: 58, A: 240}
		t.BgButtonHov = color.RGBA{R: 54, G: 60, B: 74, A: 250}
		t.BgChip = color.RGBA{R: 35, G: 39, B: 48, A: 235}
		t.BorderDim = color.RGBA{R: 58, G: 64, B: 78, A: 205}
		t.TextPrimary = color.RGBA{R: 236, G: 240, B: 246, A: 255}
		t.TextMuted = color.RGBA{R: 152, G: 162, B: 179, A: 255}
	default: // "codex" — ChatGPT / Codex matte dark gray
		t.BgCard = color.RGBA{R: 23, G: 23, B: 23, A: alpha}
		t.BgHeader = color.RGBA{R: 31, G: 31, B: 31, A: headerAlpha}
		t.BgRow = color.RGBA{R: 33, G: 33, B: 33, A: 228}
		t.BgRowAlt = color.RGBA{R: 41, G: 41, B: 41, A: 236}
		t.BgButton = color.RGBA{R: 47, G: 47, B: 47, A: 242}
		t.BgButtonHov = color.RGBA{R: 60, G: 60, B: 60, A: 250}
		t.BgChip = color.RGBA{R: 39, G: 39, B: 39, A: 235}
		t.BorderDim = color.RGBA{R: 58, G: 58, B: 58, A: 215}
		t.TextPrimary = color.RGBA{R: 236, G: 236, B: 236, A: 255}
		t.TextMuted = color.RGBA{R: 161, G: 161, B: 170, A: 255}
	}

	t.BgActiveFill = activeFill
	t.BorderGold = accent
	t.AccentGold = accent
	t.AccentCyan = color.RGBA{R: 96, G: 165, B: 250, A: 255}
	t.TextSuccess = color.RGBA{R: 52, G: 211, B: 153, A: 255}
	t.TextWarn = color.RGBA{R: 251, G: 191, B: 36, A: 255}
	t.TextDanger = color.RGBA{R: 248, G: 113, B: 113, A: 255}
	t.TextFire = color.RGBA{R: 251, G: 146, B: 60, A: 255}
	t.TextCold = color.RGBA{R: 96, G: 165, B: 250, A: 255}
	t.TextLight = color.RGBA{R: 250, G: 204, B: 21, A: 255}
	t.TextChaos = color.RGBA{R: 192, G: 132, B: 252, A: 255}

	fs := cfg.FontScale
	t.FontTitle = &text.GoTextFace{Source: t.uiSrc, Size: 14.5 * fs}
	t.FontBody = &text.GoTextFace{Source: t.uiSrc, Size: 12.5 * fs}
	t.FontSmall = &text.GoTextFace{Source: t.uiSrc, Size: 11.0 * fs}
	t.FontMono = &text.GoTextFace{Source: t.monoSrc, Size: 11.5 * fs}
}

// S scales a layout dimension by the configured UIScale.
func (t *Theme) S(v float32) float32 {
	if t == nil || t.Style.UIScale <= 0 {
		return v
	}
	return v * float32(t.Style.UIScale)
}

// RarityColor returns authentic Path of Exile 2 item rarity accent colors tuned for dark gray.
func (t *Theme) RarityColor(r domain.Rarity) color.RGBA {
	switch r {
	case domain.RarityMagic:
		return color.RGBA{R: 147, G: 165, B: 255, A: 255}
	case domain.RarityRare:
		return color.RGBA{R: 250, G: 224, B: 120, A: 255}
	case domain.RarityUnique:
		return color.RGBA{R: 217, G: 130, B: 74, A: 255}
	case domain.RarityCurrency:
		return color.RGBA{R: 208, G: 196, B: 166, A: 255}
	case domain.RarityGem:
		return color.RGBA{R: 45, G: 212, B: 191, A: 255}
	default:
		return t.TextPrimary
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
