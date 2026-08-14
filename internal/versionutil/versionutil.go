package versionutil

import (
	"fmt"
	"strings"

	"github.com/Masterminds/semver/v3"

	"ihavedone.com/ihd/internal/fragment"
)

// Parse validates and parses a version string.
func Parse(v string) (*semver.Version, error) {
	return semver.NewVersion(v)
}

// HighestSeverity returns the highest-ranked Severity among entries, or ""
// if entries is empty.
func HighestSeverity(entries []*fragment.Entry) fragment.Severity {
	var best fragment.Severity
	bestRank := -1
	for _, e := range entries {
		if r := e.Severity.Rank(); r > bestRank {
			bestRank = r
			best = e.Severity
		}
	}
	return best
}

// Bump applies the highest severity among entries to latest (patch if
// entries is empty).
func Bump(latest string, entries []*fragment.Entry) (string, error) {
	base, err := semver.NewVersion(latest)
	if err != nil {
		return "", fmt.Errorf("parse version %q: %w", latest, err)
	}

	var next semver.Version
	switch HighestSeverity(entries) {
	case fragment.SeverityMajor:
		next = base.IncMajor()
	case fragment.SeverityMinor:
		next = base.IncMinor()
	default:
		next = base.IncPatch()
	}

	if strings.HasPrefix(latest, "v") {
		return "v" + next.String(), nil
	}
	return next.String(), nil
}

// GreaterThan reports whether a is a greater semver than b.
func GreaterThan(a, b string) (bool, error) {
	va, err := semver.NewVersion(a)
	if err != nil {
		return false, fmt.Errorf("parse version %q: %w", a, err)
	}
	vb, err := semver.NewVersion(b)
	if err != nil {
		return false, fmt.Errorf("parse version %q: %w", b, err)
	}
	return va.GreaterThan(vb), nil
}

// Inputs are the pre-resolved facts NextVersion needs.
type Inputs struct {
	LatestVersion string
	OnLatestTag   bool
	Dirty         bool
	ShortSHA      string
	Entries       []*fragment.Entry
}

// NextVersion computes a git-describe-like suggestion for the next version.
func NextVersion(in Inputs) (string, error) {
	latest := in.LatestVersion

	if in.OnLatestTag {
		if in.Dirty {
			return latest + "-dirty", nil
		}
		return latest, nil
	}

	bumped, err := Bump(latest, in.Entries)
	if err != nil {
		return "", err
	}

	result := bumped + "-pending-" + in.ShortSHA
	if in.Dirty {
		result += "-dirty"
	}
	return result, nil
}
