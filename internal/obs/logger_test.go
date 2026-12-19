package obs

import (
	"bytes"
	"context"
	"errors"
	"io"
	"strings"
	"testing"
)

type failWriter struct{}

func (failWriter) Write([]byte) (int, error) { return 0, errors.New("invalid handle") }

func TestLoggerRedactionAndLevels(t *testing.T) {
	var buf bytes.Buffer
	logger := NewLoggerTo(&buf, "debug")
	logger.Debug("auth check",
		"poesessid", "super-secret-value",
		"cookie", "abc=123",
		"authorization", "Bearer xyz",
		"public", "visible",
	)
	out := buf.String()
	if strings.Contains(out, "super-secret-value") || strings.Contains(out, "abc=123") || strings.Contains(out, "Bearer xyz") {
		t.Fatalf("secret leaked in logs: %s", out)
	}
	if !strings.Contains(out, "[REDACTED]") || !strings.Contains(out, "visible") {
		t.Fatalf("expected redacted marker and public field: %s", out)
	}
	for _, lvl := range []string{"warn", "warning", "error", "info"} {
		_ = NewLoggerTo(&buf, lvl)
	}
}

func TestBestEffortMultiWriter(t *testing.T) {
	var buf bytes.Buffer
	w := bestEffortMultiWriter{writers: []io.Writer{failWriter{}, &buf}}
	n, err := w.Write([]byte("hello"))
	if err != nil || n != 5 || buf.String() != "hello" {
		t.Fatalf("multiwriter failed: n=%d err=%v buf=%q", n, err, buf.String())
	}
}

func TestStartPprofGuard(t *testing.T) {
	var buf bytes.Buffer
	logger := NewLoggerTo(&buf, "info")

	// Empty addr is no-op.
	if err := StartPprof("", logger)(context.Background()); err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
	// Non-loopback refused.
	if err := StartPprof("0.0.0.0:6060", logger)(context.Background()); err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
	if !strings.Contains(buf.String(), "refusing") {
		t.Fatalf("expected refusal warning, got %s", buf.String())
	}
}
