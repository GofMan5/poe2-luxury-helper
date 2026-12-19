// Package economy orchestrates multi-source PoE2 economy syncing (poe.ninja + poe2scout)
// with singleflight deduplication and lock-free atomic.Pointer snapshots.
package economy

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"sync/atomic"
	"time"

	"golang.org/x/sync/singleflight"

	"github.com/gofman5/poe2-luxury-helper/internal/domain"
	"github.com/gofman5/poe2-luxury-helper/internal/poe2/valuation"
)

// Resolver manages the active immutable EconomySnapshot and refreshes it from sources.
type Resolver struct {
	sources  []domain.EconomySource
	store    domain.Store
	logger   *slog.Logger
	snapshot atomic.Pointer[domain.EconomySnapshot]
	group    singleflight.Group
}

// NewResolver builds an economy Resolver seeded with a safe default snapshot.
func NewResolver(store domain.Store, logger *slog.Logger, sources ...domain.EconomySource) *Resolver {
	r := &Resolver{
		sources: sources,
		store:   store,
		logger:  logger,
	}
	r.snapshot.Store(&domain.EconomySnapshot{
		League:    "Standard",
		Rates:     valuation.DefaultRates(),
		Items:     map[string]domain.EconomyItem{},
		ByID:      map[string]domain.EconomyItem{},
		UpdatedAt: time.Time{},
	})
	return r
}

// Snapshot returns the current lock-free immutable economy snapshot.
func (r *Resolver) Snapshot() *domain.EconomySnapshot {
	return r.snapshot.Load()
}

// LoadCached seeds the in-memory snapshot from SQLite for instant cold startup.
func (r *Resolver) LoadCached(ctx context.Context, league string) error {
	if r.store == nil {
		return nil
	}
	snap, err := r.store.LoadEconomySnapshot(ctx, league)
	if err != nil {
		return err
	}
	if snap != nil && len(snap.Items) > 0 {
		r.snapshot.Store(snap)
	}
	return nil
}

// Refresh fetches updated economy data using singleflight to avoid duplicate network calls.
func (r *Resolver) Refresh(ctx context.Context, league string) (*domain.EconomySnapshot, error) {
	v, err, _ := r.group.Do(league, func() (any, error) {
		var lastErr error
		for _, src := range r.sources {
			snap, sErr := src.FetchSnapshot(ctx, league)
			if errors.Is(sErr, domain.ErrNotModified) {
				r.logger.Debug("economy snapshot unchanged (304)",
					slog.String("source", src.Name()),
					slog.String("league", league),
				)
				return r.snapshot.Load(), nil
			}
			if sErr != nil {
				lastErr = sErr
				r.logger.Warn("economy source failed, trying fallback",
					slog.String("source", src.Name()),
					slog.String("league", league),
					slog.String("err", sErr.Error()),
				)
				continue
			}
			r.snapshot.Store(snap)
			if r.store != nil {
				if saveErr := r.store.SaveEconomySnapshot(ctx, snap); saveErr != nil {
					r.logger.Warn("failed to persist economy snapshot", slog.String("err", saveErr.Error()))
				}
			}
			r.logger.Info("economy snapshot updated",
				slog.String("source", src.Name()),
				slog.String("league", league),
				slog.Int("items", len(snap.Items)),
			)
			return snap, nil
		}
		if lastErr == nil {
			lastErr = fmt.Errorf("no economy sources configured")
		}
		return r.snapshot.Load(), lastErr
	})
	if err != nil {
		return r.snapshot.Load(), err
	}
	snap, _ := v.(*domain.EconomySnapshot)
	return snap, nil
}
