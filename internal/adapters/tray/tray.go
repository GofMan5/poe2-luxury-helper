// Package tray provides a pure-Go CGO-free system tray icon using github.com/gogpu/systray.
package tray

import (
	"bytes"
	"context"
	"image"
	"image/color"
	"image/png"
	"log/slog"

	"github.com/gogpu/systray"
)

// Actions holds callbacks wired from the app layer.
type Actions struct {
	OnToggleHub      func()
	OnRefreshEconomy func()
	OnCheckUpdates   func()
	OnPanicHide      func()
	OnQuit           func()
}

// Run starts the system tray and exits cleanly when ctx is cancelled.
func Run(ctx context.Context, logger *slog.Logger, actions Actions) {
	st, err := systray.New(nil)
	if err != nil {
		logger.Warn("system tray unavailable", slog.String("err", err.Error()))
		<-ctx.Done()
		return
	}

	menu := systray.NewMenu()
	menu.Add("Open Widget Hub (Shift+Space)", func() {
		if actions.OnToggleHub != nil {
			go actions.OnToggleHub()
		}
	})
	menu.Add("Refresh Economy Snapshot", func() {
		if actions.OnRefreshEconomy != nil {
			go actions.OnRefreshEconomy()
		}
	})
	menu.Add("Check for Updates", func() {
		if actions.OnCheckUpdates != nil {
			go actions.OnCheckUpdates()
		}
	})
	menu.Add("Panic Hide Overlay (Ctrl+Alt+H)", func() {
		if actions.OnPanicHide != nil {
			go actions.OnPanicHide()
		}
	})
	menu.AddSeparator()
	menu.Add("Quit", func() {
		if actions.OnQuit != nil {
			go actions.OnQuit()
		}
	})

	st.SetIcon(buildDiamondPNG()).
		SetTooltip("POE2 Luxury Helper — Shift+Space Hub, Ctrl+D Price Check").
		SetMenu(menu).
		OnClick(func() {
			if actions.OnToggleHub != nil {
				go actions.OnToggleHub()
			}
		}).
		Show()

	go func() {
		<-ctx.Done()
		st.Remove()
	}()

	if err := st.Run(); err != nil && ctx.Err() == nil {
		logger.Warn("system tray loop stopped", slog.String("err", err.Error()))
	}
}

// buildDiamondPNG generates a crisp 32x32 antique-gold diamond PNG in pure Go.
func buildDiamondPNG() []byte {
	const size = 32
	img := image.NewNRGBA(image.Rect(0, 0, size, size))
	gold := color.NRGBA{R: 200, G: 162, B: 95, A: 255}
	highlight := color.NRGBA{R: 240, G: 206, B: 132, A: 255}
	obsidian := color.NRGBA{R: 20, G: 18, B: 16, A: 255}

	for y := range size {
		for x := range size {
			dx := abs(x*2 - (size - 1))
			dy := abs(y*2 - (size - 1))
			d := dx + dy
			switch {
			case d <= 16 && x < size/2 && y < size/2:
				img.SetNRGBA(x, y, highlight)
			case d <= 18:
				img.SetNRGBA(x, y, gold)
			case d <= 24:
				img.SetNRGBA(x, y, obsidian)
			}
		}
	}

	var buf bytes.Buffer
	_ = png.Encode(&buf, img)
	return buf.Bytes()
}

func abs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}
