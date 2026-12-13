// Package version is intended to manage the semantic versioning of the flakehunt tool.
// Unifies version management under one umbrella.
package version

import (
	"strings"

	"github.com/Masterminds/semver/v3"
)

// Commit returns the lowercase embedded commit hash from internal/version/commit.txt.
func Commit() string {
	return strings.TrimSpace(strings.ToLower(commit))
}

// SemVer returns the embedded build version as a parsed semver value.
//
// The version string is sourced from internal/version/version.txt
// via go:embed. It delegates the parseVersion which trims whitespace
// before parsing and falls back to 0.0.0 on any parse error.
func SemVer() *semver.Version {
	return parseVersion(version)
}

func parseVersion(raw string) *semver.Version {
	if v, err := semver.NewVersion(strings.TrimSpace(raw)); err == nil {
		return v
	}

	return semver.New(0, 0, 0, "", "")
}

// Number returns the semantic version as a string without the "v" prefix.
func Number() string {
	return SemVer().String()
}

// Tag returns the semantic version as a string with the "v" prefix.
func Tag() string {
	return "v" + SemVer().String()
}
