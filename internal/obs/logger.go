// Package obs configures structured logging with automatic secret redaction,
// persistent file logging (for -H=windowsgui builds), and optional loopback pprof.
package obs

import (
	"context"
	"io"
	"log/slog"
	"net/http"
	_ "net/http/pprof" //nolint:gosec // enabled only when user explicitly passes a loopback addr
	"os"
	"path/filepath"
	"strings"
	"time"
)

var secretKeys = []string{
	"poesessid",
	"cookie",
	"authorization",
	"token",
	"secret",
	"password",
}

// bestEffortMultiWriter writes to every writer without stopping when one fails
// (critical on Windows -H=windowsgui where os.Stderr can be an invalid handle).
type bestEffortMultiWriter struct {
	writers []io.Writer
}

func (m bestEffortMultiWriter) Write(p []byte) (int, error) {
	for _, w := range m.writers {
		if w != nil {
			_, _ = w.Write(p)
		}
	}
	return len(p), nil
}

// NewLogger creates a structured slog.Logger that redacts credentials before output
// and writes to %APPDATA%\poe2-luxury-helper\poe2overlay.log (plus stderr when present).
func NewLogger(level string) *slog.Logger {
	var w io.Writer = os.Stderr
	if cfgDir, err := os.UserConfigDir(); err == nil {
		logDir := filepath.Join(cfgDir, "poe2-luxury-helper")
		if os.MkdirAll(logDir, 0o750) == nil {
			logPath := filepath.Join(logDir, "poe2overlay.log")
			if f, fErr := os.OpenFile(logPath, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o600); fErr == nil { //nolint:gosec // fixed user config log path
				w = bestEffortMultiWriter{writers: []io.Writer{f, os.Stderr}}
			}
		}
	}
	return NewLoggerTo(w, level)
}

// NewLoggerTo creates a structured redacting logger writing to w.
func NewLoggerTo(w io.Writer, level string) *slog.Logger {
	var lvl slog.Level
	switch strings.ToLower(strings.TrimSpace(level)) {
	case "debug":
		lvl = slog.LevelDebug
	case "warn", "warning":
		lvl = slog.LevelWarn
	case "error":
		lvl = slog.LevelError
	default:
		lvl = slog.LevelInfo
	}

	opts := &slog.HandlerOptions{
		Level: lvl,
		ReplaceAttr: func(_ []string, a slog.Attr) slog.Attr {
			if isSecretKey(a.Key) {
				return slog.String(a.Key, "[REDACTED]")
			}
			return a
		},
	}
	return slog.New(slog.NewTextHandler(w, opts))
}

func isSecretKey(key string) bool {
	lk := strings.ToLower(key)
	for _, s := range secretKeys {
		if strings.Contains(lk, s) {
			return true
		}
	}
	return false
}

// StartPprof starts a loopback-only pprof server when addr is explicitly configured.
func StartPprof(addr string, logger *slog.Logger) func(context.Context) error {
	addr = strings.TrimSpace(addr)
	if addr == "" {
		return func(context.Context) error { return nil }
	}
	if !strings.HasPrefix(addr, "127.0.0.1:") && !strings.HasPrefix(addr, "localhost:") && !strings.HasPrefix(addr, "[::1]:") {
		logger.Warn("refusing to bind pprof on non-loopback address", slog.String("addr", addr))
		return func(context.Context) error { return nil }
	}
	srv := &http.Server{
		Addr:              addr,
		ReadHeaderTimeout: 5 * time.Second,
	}
	go func() {
		logger.Info("pprof debug server listening", slog.String("addr", addr))
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Warn("pprof server exited", slog.String("err", err.Error()))
		}
	}()
	return srv.Shutdown
}
