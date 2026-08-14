package fragment

import (
	"fmt"
	"strings"
)

// Severity dictates the semver bump a pending entry contributes at release time.
type Severity string

const (
	SeverityPatch Severity = "patch"
	SeverityMinor Severity = "minor"
	SeverityMajor Severity = "major"
)

const (
	rankNone = iota
	rankPatch
	rankMinor
	rankMajor
)

// ParseSeverity normalizes a case-insensitive severity string to its canonical form.
func ParseSeverity(s string) (Severity, error) {
	switch strings.ToLower(s) {
	case string(SeverityPatch):
		return SeverityPatch, nil
	case string(SeverityMinor):
		return SeverityMinor, nil
	case string(SeverityMajor):
		return SeverityMajor, nil
	}
	return "", fmt.Errorf("invalid severity %q: must be one of patch, minor, major", s)
}

// Rank orders severities so the highest among a set of pending entries can be found;
// higher is a bigger bump.
func (s Severity) Rank() int {
	switch s {
	case SeverityMajor:
		return rankMajor
	case SeverityMinor:
		return rankMinor
	case SeverityPatch:
		return rankPatch
	default:
		return rankNone
	}
}
