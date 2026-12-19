package logtail

import (
	"context"
	"log/slog"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/gofman5/poe2-luxury-helper/internal/domain"
)

func TestTailerSkipsHistoryAndEmitsNewEvents(t *testing.T) {
	dir := t.TempDir()
	logPath := filepath.Join(dir, "Client.txt")
	initial := "2026/12/19 12:00:00 1000 [INFO Client 1] : You have entered Clearfell.\n"
	if err := os.WriteFile(logPath, []byte(initial), 0o600); err != nil {
		t.Fatal(err)
	}

	out := make(chan domain.LogEvent, 8)
	tailer := NewTailer(logPath, out, slog.New(slog.DiscardHandler))
	tailer.pollInterval = 20 * time.Millisecond

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	done := make(chan struct{})
	go func() {
		defer close(done)
		_ = tailer.Run(ctx)
	}()

	// Wait for initial EOF attach.
	time.Sleep(80 * time.Millisecond)
	select {
	case ev := <-out:
		t.Fatalf("must not replay historical lines, got %+v", ev)
	default:
	}

	// Append a new zone line.
	f, err := os.OpenFile(logPath, os.O_APPEND|os.O_WRONLY, 0o600)
	if err != nil {
		t.Fatal(err)
	}
	_, _ = f.WriteString("2026/12/19 12:01:00 1001 [INFO Client 1] : You have entered The Hunting Grounds.\n")
	_ = f.Close()

	select {
	case ev := <-out:
		if ev.Kind != domain.EventZoneEntered || ev.ZoneName != "The Hunting Grounds" {
			t.Fatalf("unexpected event: %+v", ev)
		}
	case <-time.After(time.Second):
		t.Fatal("timed out waiting for appended zone event")
	}

	// Empty path idles cleanly until cancel.
	idle := NewTailer("", out, slog.New(slog.DiscardHandler))
	iCtx, iCancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer iCancel()
	if err := idle.Run(iCtx); err != nil {
		t.Fatalf("idle tailer err: %v", err)
	}

	cancel()
	<-done
}
