package economy

import (
	"context"
	"errors"
	"log/slog"
	"testing"

	"github.com/gofman5/poe2-luxury-helper/internal/domain"
)

type stubSource struct {
	name string
	snap *domain.EconomySnapshot
	err  error
}

func (s stubSource) Name() string { return s.name }
func (s stubSource) FetchSnapshot(_ context.Context, _ string) (*domain.EconomySnapshot, error) {
	return s.snap, s.err
}

func TestResolverRefreshFallbackAndNotModified(t *testing.T) {
	logger := slog.New(slog.DiscardHandler)
	good := &domain.EconomySnapshot{
		League: "TestLeague",
		Items:  map[string]domain.EconomyItem{"divine orb": {Name: "Divine Orb", ChaosValue: 20}},
	}

	// Primary fails -> falls back to secondary.
	r := NewResolver(nil, logger,
		stubSource{name: "primary", err: errors.New("boom")},
		stubSource{name: "fallback", snap: good},
	)
	got, err := r.Refresh(context.Background(), "TestLeague")
	if err != nil || got.Items["divine orb"].ChaosValue != 20 {
		t.Fatalf("unexpected fallback result: got=%+v err=%v", got, err)
	}

	// 304 Not Modified keeps previous snapshot.
	r304 := NewResolver(nil, logger, stubSource{name: "primary", err: domain.ErrNotModified})
	r304.snapshot.Store(good)
	got, err = r304.Refresh(context.Background(), "TestLeague")
	if err != nil || len(got.Items) != 1 {
		t.Fatalf("304 should retain snapshot: got=%+v err=%v", got, err)
	}

	// No sources configured -> error.
	empty := NewResolver(nil, logger)
	if _, err := empty.Refresh(context.Background(), "TestLeague"); err == nil {
		t.Fatal("expected error when no sources configured")
	}
}
