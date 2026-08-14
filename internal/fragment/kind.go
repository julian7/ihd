package fragment

import (
	"fmt"
	"strings"
)

// Kind is a Keep a Changelog v1.1.0 canonical change category.
type Kind string

const (
	KindAdded      Kind = "Added"
	KindChanged    Kind = "Changed"
	KindDeprecated Kind = "Deprecated"
	KindRemoved    Kind = "Removed"
	KindFixed      Kind = "Fixed"
	KindSecurity   Kind = "Security"
)

// KindOrder returns the canonical Keep a Changelog rendering order.
func KindOrder() []Kind {
	return []Kind{KindAdded, KindChanged, KindDeprecated, KindRemoved, KindFixed, KindSecurity}
}

// ParseKind normalizes a case-insensitive kind string to its canonical form.
func ParseKind(s string) (Kind, error) {
	for _, k := range KindOrder() {
		if strings.EqualFold(string(k), s) {
			return k, nil
		}
	}
	return "", fmt.Errorf("invalid kind %q: must be one of Added, Changed, Deprecated, Removed, Fixed, Security", s)
}
