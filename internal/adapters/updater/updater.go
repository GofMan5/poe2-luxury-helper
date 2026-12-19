// Package updater checks for and applies SHA-256 verified GitHub Releases updates
// using github.com/creativeprojects/go-selfupdate (zero custom update protocol).
package updater

import (
	"context"
	"fmt"
	"os"
	"strings"

	"github.com/creativeprojects/go-selfupdate"

	"github.com/gofman5/poe2-luxury-helper/internal/version"
)

// ReleaseInfo describes an available update returned by Check.
type ReleaseInfo struct {
	Version string
	URL     string
	Notes   string
	raw     *selfupdate.Release
}

// Updater wraps go-selfupdate configured for GitHub Releases + checksums.txt verification.
type Updater struct {
	slug    selfupdate.Repository
	current string
	engine  *selfupdate.Updater
}

// New constructs an Updater bound to repoSlug (e.g., "GofMan5/poe2-luxury-helper") and currentVersion.
func New(repoSlug, currentVersion string) (*Updater, error) {
	if strings.TrimSpace(repoSlug) == "" {
		repoSlug = version.RepoSlug
	}
	src, err := selfupdate.NewGitHubSource(selfupdate.GitHubConfig{})
	if err != nil {
		return nil, fmt.Errorf("create github update source: %w", err)
	}
	eng, err := selfupdate.NewUpdater(selfupdate.Config{
		Source: src,
		Validator: &selfupdate.ChecksumValidator{
			UniqueFilename: "checksums.txt",
		},
		// Match only the portable Windows zip archive (not Setup.exe or poe2probe.exe).
		Filters: []string{`poe2-luxury-helper_.*_windows_amd64\.zip$`},
	})
	if err != nil {
		return nil, fmt.Errorf("create selfupdate engine: %w", err)
	}
	return &Updater{
		slug:    selfupdate.ParseSlug(repoSlug),
		current: strings.TrimPrefix(strings.TrimSpace(currentVersion), "v"),
		engine:  eng,
	}, nil
}

// Check queries GitHub Releases and returns a newer release when available.
// Local "dev" builds return (nil, false, nil) so developers are never overwritten.
func (u *Updater) Check(ctx context.Context) (*ReleaseInfo, bool, error) {
	if u.current == "" || u.current == "dev" {
		return nil, false, nil
	}
	rel, found, err := u.engine.DetectLatest(ctx, u.slug)
	if err != nil {
		return nil, false, fmt.Errorf("detect latest release: %w", err)
	}
	if !found || rel == nil || rel.LessOrEqual(u.current) {
		return nil, false, nil
	}
	return &ReleaseInfo{
		Version: rel.Version(),
		URL:     rel.URL,
		Notes:   rel.ReleaseNotes,
		raw:     rel,
	}, true, nil
}

// Apply downloads, SHA-256 verifies via checksums.txt, and atomically replaces the running executable.
func (u *Updater) Apply(ctx context.Context, info *ReleaseInfo) error {
	if info == nil || info.raw == nil {
		return fmt.Errorf("no release info to apply")
	}
	exe, err := os.Executable()
	if err != nil {
		return fmt.Errorf("resolve executable path: %w", err)
	}
	if err := u.engine.UpdateTo(ctx, info.raw, exe); err != nil {
		return fmt.Errorf("apply update %s: %w", info.Version, err)
	}
	return nil
}
