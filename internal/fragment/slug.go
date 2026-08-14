package fragment

import (
	"regexp"
	"strings"
)

var slugNonAlnum = regexp.MustCompile(`[^a-z0-9]+`)

const (
	slugMaxLen   = 50
	fallbackSlug = "entry"
)

// Slugify turns a message into a lowercase, hyphenated filename component.
func Slugify(message string) string {
	s := strings.ToLower(message)
	s = slugNonAlnum.ReplaceAllString(s, "-")
	s = strings.Trim(s, "-")
	if len(s) > slugMaxLen {
		s = strings.Trim(s[:slugMaxLen], "-")
	}
	if s == "" {
		return fallbackSlug
	}
	return s
}
