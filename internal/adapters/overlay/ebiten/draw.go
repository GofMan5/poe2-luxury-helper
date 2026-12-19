package ebiten

import (
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"

	"github.com/gofman5/poe2-luxury-helper/internal/domain"
)

type rectF struct {
	X, Y, W, H float32
}

func (r rectF) Contains(px, py float32) bool {
	return px >= r.X && px <= r.X+r.W && py >= r.Y && py <= r.Y+r.H
}

type hitButton struct {
	Rect    rectF
	OnClick func()
}

type dragRegion struct {
	ID   domain.WidgetID
	Rect rectF
}

func drawCard(screen *ebiten.Image, t *Theme, r rectF, accent color.RGBA) {
	// Outer soft shadow for floating depth over bright PoE2 scenes.
	shadow := color.RGBA{R: 0, G: 0, B: 0, A: 120}
	vector.FillRect(screen, r.X+3, r.Y+4, r.W, r.H, shadow, false)
	// Main obsidian body.
	vector.FillRect(screen, r.X, r.Y, r.W, r.H, t.BgCard, false)
	// Header strip.
	vector.FillRect(screen, r.X, r.Y, r.W, 30, t.BgHeader, false)
	// Thin top rarity/gold accent bar.
	vector.FillRect(screen, r.X, r.Y, r.W, 2.5, accent, false)
	// Crisp antique-gold outer border.
	vector.StrokeRect(screen, r.X, r.Y, r.W, r.H, 1.0, t.BorderDim, false)
}

func drawText(screen *ebiten.Image, face *text.GoTextFace, s string, x, y float64, c color.RGBA) {
	if s == "" || face == nil {
		return
	}
	op := &text.DrawOptions{}
	op.GeoM.Translate(x, y)
	op.ColorScale.ScaleWithColor(c)
	text.Draw(screen, s, face, op)
}

func drawButton(screen *ebiten.Image, t *Theme, r rectF, label string, mx, my float32, active bool, onClick func(), hits *[]hitButton) {
	hovered := r.Contains(mx, my)
	bg := t.BgButton
	border := t.BorderDim
	txt := t.TextPrimary
	if active {
		bg = color.RGBA{R: 86, G: 66, B: 34, A: 245}
		border = t.BorderGold
		txt = t.AccentGold
	} else if hovered {
		bg = t.BgButtonHov
		border = t.BorderGold
	}
	vector.FillRect(screen, r.X, r.Y, r.W, r.H, bg, false)
	vector.StrokeRect(screen, r.X, r.Y, r.W, r.H, 1.0, border, false)
	w, _ := text.Measure(label, t.FontSmall, 0)
	tx := float64(r.X) + (float64(r.W)-w)/2
	ty := float64(r.Y) + (float64(r.H)-t.FontSmall.Size)/2 - 1
	drawText(screen, t.FontSmall, label, tx, ty, txt)
	if onClick != nil && hits != nil {
		*hits = append(*hits, hitButton{Rect: r, OnClick: onClick})
	}
}

func drawSparkline(screen *ebiten.Image, data []float64, r rectF, lineColor color.RGBA) {
	if len(data) < 2 {
		return
	}
	minV, maxV := data[0], data[0]
	for _, v := range data[1:] {
		if v < minV {
			minV = v
		}
		if v > maxV {
			maxV = v
		}
	}
	span := maxV - minV
	if span <= 0 {
		span = 1
	}
	stepX := r.W / float32(len(data)-1)
	for i := range len(data) - 1 {
		x0 := r.X + float32(i)*stepX
		y0 := r.Y + r.H - float32((data[i]-minV)/span)*r.H
		x1 := r.X + float32(i+1)*stepX
		y1 := r.Y + r.H - float32((data[i+1]-minV)/span)*r.H
		vector.StrokeLine(screen, x0, y0, x1, y1, 1.5, lineColor, true)
	}
}

func drawProgressBar(screen *ebiten.Image, r rectF, pct float64, bg, fill color.RGBA) {
	pct = math.Max(0, math.Min(100, pct))
	vector.FillRect(screen, r.X, r.Y, r.W, r.H, bg, false)
	vector.FillRect(screen, r.X, r.Y, r.W*float32(pct/100.0), r.H, fill, false)
}

func truncate(s string, maxRunes int) string {
	runes := []rune(s)
	if len(runes) <= maxRunes {
		return s
	}
	if maxRunes <= 1 {
		return "…"
	}
	return string(runes[:maxRunes-1]) + "…"
}
