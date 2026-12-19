package hotkey

import (
	"context"
	"errors"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	ghk "golang.design/x/hotkey"

	"github.com/gofman5/poe2-luxury-helper/internal/domain"
)

type fakeHandle struct {
	ch       chan ghk.Event
	regCalls atomic.Int32
	unCalls  atomic.Int32
	regErr   error
}

func (f *fakeHandle) Register() error {
	f.regCalls.Add(1)
	return f.regErr
}

func (f *fakeHandle) Unregister() error {
	f.unCalls.Add(1)
	return nil
}

func (f *fakeHandle) Keydown() <-chan ghk.Event { return f.ch }

func TestParseChord(t *testing.T) {
	mods, key, err := ParseChord("Ctrl+Alt+E")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(mods) != 2 || key != ghk.KeyE {
		t.Fatalf("unexpected parsed chord: mods=%v key=%v", mods, key)
	}
	for _, bad := range []string{"", "Ctrl+Shift", "Ctrl+UnknownKey"} {
		if _, _, err := ParseChord(bad); err == nil {
			t.Fatalf("expected error for %q", bad)
		}
	}
}

func TestIsWASDConflict(t *testing.T) {
	for _, c := range []string{"Ctrl+D", "Ctrl+Alt+D", "Alt+W", "Shift+A", "s"} {
		if !IsWASDConflict(c) {
			t.Fatalf("expected WASD conflict for %q", c)
		}
	}
	for _, c := range []string{"Ctrl+E", "Ctrl+Alt+E", "Alt+Q", "Shift+Space", "F5", "F9", "Ctrl+Alt+H"} {
		if IsWASDConflict(c) {
			t.Fatalf("did not expect WASD conflict for %q", c)
		}
	}
}

func TestFocusGatingAndDebounce(t *testing.T) {
	var fg atomic.Bool
	out := make(chan domain.HotkeyAction, 8)
	var mu sync.Mutex
	var created []*fakeHandle
	now := time.Now()

	mgr := NewManager(out, nil).
		WithFocusCheck(fg.Load).
		WithOnlyInGame(true)
	mgr.now = func() time.Time { return now }
	mgr.factory = func(_ []ghk.Modifier, _ ghk.Key) Handle {
		h := &fakeHandle{ch: make(chan ghk.Event, 4)}
		mu.Lock()
		created = append(created, h)
		mu.Unlock()
		return h
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	done := make(chan struct{})
	go func() {
		defer close(done)
		_ = mgr.Start(ctx, []Binding{
			{Chord: "Ctrl+E", Action: domain.ActionPriceCheck},
			{Chord: "BadChord++", Action: domain.ActionHideout},
		})
	}()

	time.Sleep(20 * time.Millisecond)
	if mgr.IsRegistered() {
		t.Fatal("hotkeys must NOT be registered while PoE2 is unfocused")
	}

	// Focus PoE2 -> should register.
	fg.Store(true)
	mgr.SetActive(true)
	if !mgr.IsRegistered() {
		t.Fatal("hotkeys should register when PoE2 gains focus")
	}

	mu.Lock()
	h := created[0]
	mu.Unlock()

	// Fire twice inside cooldown -> only one event emitted.
	h.ch <- ghk.Event{}
	h.ch <- ghk.Event{}
	select {
	case act := <-out:
		if act != domain.ActionPriceCheck {
			t.Fatalf("unexpected action: %v", act)
		}
	case <-time.After(time.Second):
		t.Fatal("timed out waiting for hotkey action")
	}
	select {
	case act := <-out:
		t.Fatalf("expected debounce to drop repeat, got %v", act)
	case <-time.After(60 * time.Millisecond):
	}

	// Blur PoE2 -> should unregister immediately.
	fg.Store(false)
	mgr.SetActive(false)
	if mgr.IsRegistered() {
		t.Fatal("hotkeys should unregister immediately when PoE2 loses focus")
	}
	if h.unCalls.Load() != 1 {
		t.Fatalf("expected Unregister once, got %d", h.unCalls.Load())
	}

	// Re-focus and switch bindings live.
	fg.Store(true)
	mgr.UpdateBindings([]Binding{{Chord: "Ctrl+D", Action: domain.ActionPriceCheckPinned}}, true)
	if !mgr.IsRegistered() {
		t.Fatal("expected hotkeys re-registered after UpdateBindings while focused")
	}

	// Registration error is skipped gracefully.
	mgr.factory = func(_ []ghk.Modifier, _ ghk.Key) Handle {
		return &fakeHandle{ch: make(chan ghk.Event), regErr: errors.New("occupied")}
	}
	mgr.UpdateBindings([]Binding{{Chord: "Ctrl+Q", Action: domain.ActionOpenWiki}}, true)

	cancel()
	<-done
}
