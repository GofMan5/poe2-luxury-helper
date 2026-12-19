// Package logtail incrementally tails PoE2 Client.txt safely on Windows
// (FILE_SHARE_READ|WRITE|DELETE, seek-to-EOF on startup, truncation recovery).
package logtail

import (
	"bufio"
	"context"
	"io"
	"log/slog"
	"strings"
	"time"

	"github.com/gofman5/poe2-luxury-helper/internal/adapters/platform/win32"
	"github.com/gofman5/poe2-luxury-helper/internal/domain"
	"github.com/gofman5/poe2-luxury-helper/internal/poe2/logparser"
)

// Tailer reads only newly appended lines from Client.txt and emits parsed domain.LogEvent values.
type Tailer struct {
	path         string
	pollInterval time.Duration
	out          chan<- domain.LogEvent
	logger       *slog.Logger
}

// NewTailer constructs a Client.txt tailer.
func NewTailer(path string, out chan<- domain.LogEvent, logger *slog.Logger) *Tailer {
	return &Tailer{
		path:         path,
		pollInterval: 250 * time.Millisecond,
		out:          out,
		logger:       logger,
	}
}

// Run blocks until ctx is cancelled, automatically handling missing/rotated files.
func (t *Tailer) Run(ctx context.Context) error {
	if strings.TrimSpace(t.path) == "" {
		t.logger.Info("client log tailer idle: path not configured yet")
		<-ctx.Done()
		return nil
	}

	var offset int64
	initialized := false
	timer := time.NewTimer(10 * time.Millisecond)
	defer timer.Stop()

	for {
		select {
		case <-ctx.Done():
			return nil
		case <-timer.C:
			newOffset, didInit, err := t.pollOnce(ctx, offset, initialized)
			if err != nil {
				t.logger.Debug("client log poll waiting", slog.String("path", t.path), slog.String("err", err.Error()))
				timer.Reset(2 * time.Second)
				continue
			}
			offset = newOffset
			initialized = didInit
			timer.Reset(t.pollInterval)
		}
	}
}

func (t *Tailer) pollOnce(ctx context.Context, offset int64, initialized bool) (int64, bool, error) {
	f, err := win32.OpenSharedRead(t.path)
	if err != nil {
		return offset, initialized, err
	}
	defer func() { _ = f.Close() }()

	st, err := f.Stat()
	if err != nil {
		return offset, initialized, err
	}
	size := st.Size()

	// On first open, jump directly to EOF so we don't replay multi-GB historical logs.
	if !initialized {
		t.logger.Info("attached to Client.txt at EOF", slog.String("path", t.path), slog.Int64("bytes", size))
		return size, true, nil
	}

	// File truncated or rotated by PoE2 -> reset offset.
	if size < offset {
		offset = 0
	}
	if size == offset {
		return offset, true, nil
	}

	if _, err := f.Seek(offset, io.SeekStart); err != nil {
		return offset, true, err
	}

	reader := bufio.NewReaderSize(f, 32*1024)
	for {
		if ctx.Err() != nil {
			return offset, true, nil
		}
		line, readErr := reader.ReadString('\n')
		if len(line) > 0 && strings.HasSuffix(line, "\n") {
			offset += int64(len(line))
			if ev, ok := logparser.ParseLine(line); ok {
				select {
				case t.out <- ev:
				case <-ctx.Done():
					return offset, true, nil
				default:
				}
			}
		}
		if readErr != nil {
			break
		}
	}
	return offset, true, nil
}
