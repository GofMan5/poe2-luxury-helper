// Package hotkey registers global OS shortcuts via golang.design/x/hotkey.
package hotkey

import (
	"context"
	"fmt"
	"log/slog"
	"strings"
	"sync"

	ghk "golang.design/x/hotkey"

	"github.com/gofman5/poe2-luxury-helper/internal/domain"
)

// Binding pairs a configured chord string with a domain.HotkeyAction.
type Binding struct {
	Chord  string
	Action domain.HotkeyAction
}

// Manager owns global hotkey registrations and dispatches events on a bounded channel.
type Manager struct {
	logger *slog.Logger
	out    chan<- domain.HotkeyAction
	mu     sync.Mutex
	hooks  []*ghk.Hotkey
}

// NewManager creates a global hotkey manager.
func NewManager(out chan<- domain.HotkeyAction, logger *slog.Logger) *Manager {
	return &Manager{
		out:    out,
		logger: logger,
	}
}

// Start registers all valid bindings and listens until ctx is cancelled.
func (m *Manager) Start(ctx context.Context, bindings []Binding) error {
	var wg sync.WaitGroup
	for _, b := range bindings {
		chord := strings.TrimSpace(b.Chord)
		if chord == "" {
			continue
		}
		mods, key, err := ParseChord(chord)
		if err != nil {
			m.logger.Warn("skipping invalid hotkey chord",
				slog.String("chord", chord),
				slog.String("action", string(b.Action)),
				slog.String("err", err.Error()),
			)
			continue
		}
		hk := ghk.New(mods, key)
		if err := hk.Register(); err != nil {
			m.logger.Warn("failed to register hotkey",
				slog.String("chord", chord),
				slog.String("action", string(b.Action)),
				slog.String("err", err.Error()),
			)
			continue
		}
		m.mu.Lock()
		m.hooks = append(m.hooks, hk)
		m.mu.Unlock()

		m.logger.Info("hotkey registered",
			slog.String("chord", chord),
			slog.String("action", string(b.Action)),
		)

		action := b.Action
		wg.Go(func() {
			for {
				select {
				case <-ctx.Done():
					return
				case <-hk.Keydown():
					select {
					case m.out <- action:
					default:
						// Drop duplicate if UI is still handling previous trigger.
					}
				}
			}
		})
	}

	<-ctx.Done()
	m.unregisterAll()
	wg.Wait()
	return nil
}

func (m *Manager) unregisterAll() {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, hk := range m.hooks {
		_ = hk.Unregister()
	}
	m.hooks = nil
}

// ParseChord parses strings like "Ctrl+Alt+D", "Shift+Space", or "F5".
func ParseChord(chord string) ([]ghk.Modifier, ghk.Key, error) {
	parts := strings.Split(chord, "+")
	if len(parts) == 0 {
		return nil, 0, fmt.Errorf("empty chord")
	}
	var mods []ghk.Modifier
	var key ghk.Key
	var hasKey bool

	for _, p := range parts {
		tok := strings.ToLower(strings.TrimSpace(p))
		switch tok {
		case "ctrl", "control":
			mods = append(mods, ghk.ModCtrl)
		case "alt", "option":
			mods = append(mods, ghk.ModAlt)
		case "shift":
			mods = append(mods, ghk.ModShift)
		case "win", "super", "meta":
			mods = append(mods, ghk.ModWin)
		default:
			k, ok := parseKey(tok)
			if !ok {
				return nil, 0, fmt.Errorf("unknown key %q in chord %q", p, chord)
			}
			key = k
			hasKey = true
		}
	}
	if !hasKey {
		return nil, 0, fmt.Errorf("missing key in chord %q", chord)
	}
	return mods, key, nil
}

func parseKey(tok string) (ghk.Key, bool) {
	keys := map[string]ghk.Key{
		"a": ghk.KeyA, "b": ghk.KeyB, "c": ghk.KeyC, "d": ghk.KeyD, "e": ghk.KeyE,
		"f": ghk.KeyF, "g": ghk.KeyG, "h": ghk.KeyH, "i": ghk.KeyI, "j": ghk.KeyJ,
		"k": ghk.KeyK, "l": ghk.KeyL, "m": ghk.KeyM, "n": ghk.KeyN, "o": ghk.KeyO,
		"p": ghk.KeyP, "q": ghk.KeyQ, "r": ghk.KeyR, "s": ghk.KeyS, "t": ghk.KeyT,
		"u": ghk.KeyU, "v": ghk.KeyV, "w": ghk.KeyW, "x": ghk.KeyX, "y": ghk.KeyY,
		"z": ghk.KeyZ,
		"0": ghk.Key0, "1": ghk.Key1, "2": ghk.Key2, "3": ghk.Key3, "4": ghk.Key4,
		"5": ghk.Key5, "6": ghk.Key6, "7": ghk.Key7, "8": ghk.Key8, "9": ghk.Key9,
		"f1": ghk.KeyF1, "f2": ghk.KeyF2, "f3": ghk.KeyF3, "f4": ghk.KeyF4,
		"f5": ghk.KeyF5, "f6": ghk.KeyF6, "f7": ghk.KeyF7, "f8": ghk.KeyF8,
		"f9": ghk.KeyF9, "f10": ghk.KeyF10, "f11": ghk.KeyF11, "f12": ghk.KeyF12,
		"space": ghk.KeySpace, "tab": ghk.KeyTab, "escape": ghk.KeyEscape, "esc": ghk.KeyEscape,
		"return": ghk.KeyReturn, "enter": ghk.KeyReturn,
	}
	k, ok := keys[tok]
	return k, ok
}
