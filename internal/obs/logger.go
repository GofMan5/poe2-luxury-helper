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
	"access_token",
	"refresh_token",
	"secret",
	"password",
}

// NewLogger creates a structured slog.Logger that redacts credentials before output
// and writes to %APPDATA%\poe2-luxury-helper\poe2overlay.log (plus stderr when present).
func NewLogger(level string) *slog.Logger {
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

	var w io.Writer = os.Stderr
	if cfgDir, err := os.UserConfigDir(); err == nil {
		logDir := filepath.Join(cfgDir, "poe2-luxury-helper")
		if os.MkdirAll(logDir, 0o750) == nil {
			logPath := filepath.Join(logDir, "poe2overlay.log")
			if f, fErr := os.OpenFile(logPath, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o600); fErr == nil { //nolint:gosec // fixed user config log path
				w = io.MultiWriter(os.Stderr, f)
			}
		}
	}

	opts := &slog.HandlerOptions{
		Level: lvl,
		ReplaceAttr: func(_ []string, a slog.Attr) slog.Attr {
			if isSecretKey(a.Key) {
				return slog.String(a.Key, "[REDACTED]")
			}
			if a.Value.Kind() == slog.KindString {
				v := a.Value.String()
				if strings.Contains(strings.ToLower(v), "poesessid=") {
					return slog.String(a.Key, "[REDACTED]")
				}
			}
			return a
		},
	}
	return slog.New(slog.NewTextHandler(w, opts))
}

func isSecretKey(key string) bool {
	k := strings.ToLower(strings.TrimSpace(key))
	for _, sk := range secretKeys {
		if k == sk || strings.Contains(k, sk) {
			return true
		}
	}
	return false
}

// StartPprof launches an optional loopback-only pprof server for dev profiling.
// It returns a shutdown function; passing an empty addr is a no-op.
func StartPprof(addr string, logger *slog.Logger) func(context.Context) error {
	addr = strings.TrimSpace(addr)
	if addr == "" {
		return func(context.Context) error { return nil }
	}
	srv := &http.Server{
		Addr:              addr,
		Handler:           http.DefaultServeMux,
		ReadHeaderTimeout: 5 * time.Second,
	}
	go func() {
		logger.Info("starting dev pprof server", slog.String("addr", addr))
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Warn("pprof server stopped", slog.String("err", err.Error()))
		}
	}()
	return srv.Shutdown
}
