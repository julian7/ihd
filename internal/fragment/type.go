package fragment

import (
	"fmt"
	"strings"
)

// Type is a Keep a Changelog v1.1.0 canonical change category.
type Type string

const (
	TypeAdded      Type = "Added"
	TypeChanged    Type = "Changed"
	TypeDeprecated Type = "Deprecated"
	TypeRemoved    Type = "Removed"
	TypeFixed      Type = "Fixed"
	TypeSecurity   Type = "Security"
)

// TypeOrder returns the canonical Keep a Changelog rendering order.
func TypeOrder() []Type {
	return []Type{TypeAdded, TypeChanged, TypeDeprecated, TypeRemoved, TypeFixed, TypeSecurity}
}

// ParseType normalizes a case-insensitive type string to its canonical form.
func ParseType(s string) (Type, error) {
	for _, k := range TypeOrder() {
		if strings.EqualFold(string(k), s) {
			return k, nil
		}
	}
	return "", fmt.Errorf("invalid type %q: must be one of Added, Changed, Deprecated, Removed, Fixed, Security", s)
}
