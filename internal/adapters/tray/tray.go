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
		SetTooltip("POE2 Helper — Shift+Space Menu, Ctrl+E Price Check").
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

// buildDiamondPNG generates a crisp 32x32 Codex emerald/graphite diamond PNG in pure Go.
func buildDiamondPNG() []byte {
	const size = 32
	img := image.NewNRGBA(image.Rect(0, 0, size, size))
	emerald := color.NRGBA{R: 16, G: 163, B: 127, A: 255}
	highlight := color.NRGBA{R: 52, G: 211, B: 153, A: 255}
	graphite := color.NRGBA{R: 23, G: 23, B: 23, A: 255}

	for y := range size {
		for x := range size {
			dx := abs(x*2 - (size - 1))
			dy := abs(y*2 - (size - 1))
			d := dx + dy
			switch {
			case d <= 16 && x < size/2 && y < size/2:
				img.SetNRGBA(x, y, highlight)
			case d <= 18:
				img.SetNRGBA(x, y, emerald)
			case d <= 24:
				img.SetNRGBA(x, y, graphite)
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
