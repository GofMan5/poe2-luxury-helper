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
	hdrH := t.S(32)
	// Soft flat drop shadow for depth over bright game scenes.
	vector.FillRect(screen, r.X+2, r.Y+3, r.W, r.H, color.RGBA{R: 0, G: 0, B: 0, A: 95}, false)
	// Matte Codex dark-gray surface.
	vector.FillRect(screen, r.X, r.Y, r.W, r.H, t.BgCard, false)
	// Subtle elevated header strip + bottom hairline divider.
	vector.FillRect(screen, r.X, r.Y, r.W, hdrH, t.BgHeader, false)
	vector.FillRect(screen, r.X, r.Y+hdrH-1, r.W, 1, t.BorderDim, false)
	// Thin accent top hairline.
	vector.FillRect(screen, r.X, r.Y, r.W, 2, accent, false)
	// Clean 1px outer hairline.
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
		bg = t.BgActiveFill
		border = t.AccentGold
		txt = t.TextPrimary
	} else if hovered {
		bg = t.BgButtonHov
		border = color.RGBA{
			R: uint8(min(255, int(t.BorderDim.R)+28)),
			G: uint8(min(255, int(t.BorderDim.G)+28)),
			B: uint8(min(255, int(t.BorderDim.B)+28)),
			A: 235,
		}
	}
	vector.FillRect(screen, r.X, r.Y, r.W, r.H, bg, false)
	vector.StrokeRect(screen, r.X, r.Y, r.W, r.H, 1.0, border, false)
	if t.FontSmall != nil {
		w, _ := text.Measure(label, t.FontSmall, 0)
		tx := float64(r.X) + (float64(r.W)-w)/2
		ty := float64(r.Y) + (float64(r.H)-t.FontSmall.Size)/2 - 1
		drawText(screen, t.FontSmall, label, tx, ty, txt)
	}
	if onClick != nil && hits != nil {
		*hits = append(*hits, hitButton{Rect: r, OnClick: onClick})
	}
}

func drawSwatch(screen *ebiten.Image, t *Theme, r rectF, swatch color.RGBA, active bool, onClick func(), hits *[]hitButton) {
	vector.FillRect(screen, r.X, r.Y, r.W, r.H, swatch, false)
	if active {
		vector.StrokeRect(screen, r.X-1, r.Y-1, r.W+2, r.H+2, 1.5, t.TextPrimary, false)
	} else {
		vector.StrokeRect(screen, r.X, r.Y, r.W, r.H, 1.0, t.BorderDim, false)
	}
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
