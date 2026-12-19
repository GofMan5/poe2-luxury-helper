// Package version holds build-time version metadata injected via -ldflags.
package version

// Version is the semantic version tag (e.g., "0.1.0"), or "dev" for local builds.
var Version = "dev"

// Commit is the short git commit SHA when built in CI.
var Commit = "local"

// RepoSlug is the canonical GitHub repository slug used by go-selfupdate.
const RepoSlug = "GofMan5/poe2-luxury-helper"

// IsDev reports whether this binary is a local unversioned development build.
func IsDev() bool {
	return Version == "" || Version == "dev"
}
