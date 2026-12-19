// Package hotkey registers OS shortcuts via golang.design/x/hotkey, gated strictly
// to Path of Exile 2 foreground focus so desktop/browser keys are never hijacked.
package hotkey

import (
	"context"
	"fmt"
	"log/slog"
	"strings"
	"sync"
	"time"

	ghk "golang.design/x/hotkey"

	"github.com/gofman5/poe2-luxury-helper/internal/domain"
)

const defaultRepeatCooldown = 350 * time.Millisecond

// Binding pairs a configured chord string with a domain.HotkeyAction.
type Binding struct {
	Chord  string
	Action domain.HotkeyAction
}

// Handle abstracts a single registered OS hotkey for deterministic unit testing.
type Handle interface {
	Register() error
	Unregister() error
	Keydown() <-chan ghk.Event
}

// Factory creates a Handle for parsed modifiers and key.
type Factory func(mods []ghk.Modifier, key ghk.Key) Handle

type osHandle struct {
	hk *ghk.Hotkey
}

func (o osHandle) Register() error           { return o.hk.Register() }
func (o osHandle) Unregister() error         { return o.hk.Unregister() }
func (o osHandle) Keydown() <-chan ghk.Event { return o.hk.Keydown() }

func defaultFactory(mods []ghk.Modifier, key ghk.Key) Handle {
	return osHandle{hk: ghk.New(mods, key)}
}

type activeHook struct {
	binding Binding
	handle  Handle
	cancel  context.CancelFunc
}

// Manager owns focus-gated OS hotkey registrations and dispatches debounced events.
type Manager struct {
	logger   *slog.Logger
	out      chan<- domain.HotkeyAction
	factory  Factory
	isGameFG func() bool
	cooldown time.Duration

	mu         sync.Mutex
	bindings   []Binding
	onlyInGame bool
	registered bool
	hooks      []activeHook
	lastFired  map[domain.HotkeyAction]time.Time
	now        func() time.Time
	parentCtx  context.Context
	wg         sync.WaitGroup
}

// NewManager creates a global hotkey manager.
func NewManager(out chan<- domain.HotkeyAction, logger *slog.Logger) *Manager {
	if logger == nil {
		logger = slog.New(slog.DiscardHandler)
	}
	return &Manager{
		out:        out,
		logger:     logger,
		factory:    defaultFactory,
		onlyInGame: true,
		cooldown:   defaultRepeatCooldown,
		lastFired:  make(map[domain.HotkeyAction]time.Time),
		now:        time.Now,
	}
}

// WithFocusCheck configures the predicate used to verify PoE2 is foreground before firing.
func (m *Manager) WithFocusCheck(fn func() bool) *Manager {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.isGameFG = fn
	return m
}

// WithOnlyInGame toggles whether hotkeys unregister automatically when PoE2 loses focus.
func (m *Manager) WithOnlyInGame(only bool) *Manager {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.onlyInGame = only
	return m
}

// Start saves bindings, waits for focus transitions via SetActive, and exits on ctx cancel.
func (m *Manager) Start(ctx context.Context, bindings []Binding) error {
	m.mu.Lock()
	m.parentCtx = ctx
	m.bindings = append([]Binding(nil), bindings...)
	shouldReg := !m.onlyInGame || (m.isGameFG != nil && m.isGameFG())
	m.mu.Unlock()

	if shouldReg {
		m.SetActive(true)
	} else {
		m.logger.Info("hotkeys armed (waiting for Path of Exile 2 focus)")
	}

	<-ctx.Done()
	m.unregisterAll()
	m.wg.Wait()
	return nil
}

// SetActive registers hotkeys when active==true (PoE2 focused) and unregisters all
// hotkeys when active==false so desktop/browser shortcuts are never intercepted.
func (m *Manager) SetActive(active bool) {
	m.mu.Lock()
	if m.parentCtx == nil || m.parentCtx.Err() != nil {
		m.mu.Unlock()
		return
	}
	want := active || !m.onlyInGame
	if want == m.registered {
		m.mu.Unlock()
		return
	}
	if !want {
		m.mu.Unlock()
		m.unregisterAll()
		return
	}
	ctx := m.parentCtx
	bindings := append([]Binding(nil), m.bindings...)
	m.registered = true
	m.mu.Unlock()

	var created []activeHook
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
		hk := m.factory(mods, key)
		if err := hk.Register(); err != nil {
			m.logger.Warn("failed to register hotkey",
				slog.String("chord", chord),
				slog.String("action", string(b.Action)),
				slog.String("err", err.Error()),
			)
			continue
		}
		hCtx, hCancel := context.WithCancel(ctx)
		hook := activeHook{binding: b, handle: hk, cancel: hCancel}
		created = append(created, hook)

		m.logger.Info("hotkey registered",
			slog.String("chord", chord),
			slog.String("action", string(b.Action)),
			slog.Bool("wasd_conflict", IsWASDConflict(chord)),
		)

		action := b.Action
		m.wg.Go(func() {
			for {
				select {
				case <-hCtx.Done():
					return
				case _, ok := <-hk.Keydown():
					if !ok {
						return
					}
					m.dispatch(action)
				}
			}
		})
	}

	m.mu.Lock()
	// Handle race if SetActive(false) or cancel happened during registration loop.
	if !m.registered || m.parentCtx == nil || m.parentCtx.Err() != nil {
		m.mu.Unlock()
		for _, h := range created {
			h.cancel()
			_ = h.handle.Unregister()
		}
		return
	}
	m.hooks = created
	m.mu.Unlock()
}

// UpdateBindings atomically swaps hotkey bindings and only-in-game policy live.
func (m *Manager) UpdateBindings(bindings []Binding, onlyInGame bool) {
	m.mu.Lock()
	m.bindings = append([]Binding(nil), bindings...)
	m.onlyInGame = onlyInGame
	wasReg := m.registered
	m.mu.Unlock()

	if wasReg {
		m.unregisterAll()
	}
	m.mu.Lock()
	shouldReg := !m.onlyInGame || (m.isGameFG != nil && m.isGameFG())
	m.mu.Unlock()
	if shouldReg {
		m.SetActive(true)
	}
}

// IsRegistered reports whether hotkeys are currently registered with the OS.
func (m *Manager) IsRegistered() bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.registered
}

func (m *Manager) dispatch(action domain.HotkeyAction) {
	m.mu.Lock()
	if m.onlyInGame && m.isGameFG != nil && !m.isGameFG() {
		m.mu.Unlock()
		return
	}
	now := m.now()
	if last, ok := m.lastFired[action]; ok && now.Sub(last) < m.cooldown {
		m.mu.Unlock()
		return // ignore key auto-repeat while held down
	}
	m.lastFired[action] = now
	m.mu.Unlock()

	select {
	case m.out <- action:
	default:
	}
}

func (m *Manager) unregisterAll() {
	m.mu.Lock()
	hooks := m.hooks
	m.hooks = nil
	wasReg := m.registered
	m.registered = false
	m.mu.Unlock()

	if len(hooks) > 0 {
		for _, h := range hooks {
			h.cancel()
			_ = h.handle.Unregister()
		}
	}
	if wasReg {
		m.logger.Info("hotkeys released (PoE2 unfocused)")
	}
}

// IsWASDConflict reports whether chord uses a WASD movement key (W, A, S, or D).
func IsWASDConflict(chord string) bool {
	for _, p := range strings.Split(chord, "+") {
		switch strings.ToLower(strings.TrimSpace(p)) {
		case "w", "a", "s", "d":
			return true
		}
	}
	return false
}

// ParseChord parses strings like "Ctrl+Alt+D", "Shift+Space", or "F5".
func ParseChord(chord string) ([]ghk.Modifier, ghk.Key, error) {
	chord = strings.TrimSpace(chord)
	if chord == "" {
		return nil, 0, fmt.Errorf("empty chord")
	}
	parts := strings.Split(chord, "+")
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
