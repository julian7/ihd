package versionutil

import (
	"testing"

	"ihavedone.com/ihd/internal/fragment"
)

func entries(severities ...fragment.Severity) []*fragment.Entry {
	out := make([]*fragment.Entry, 0, len(severities))
	for _, s := range severities {
		out = append(out, fragment.New("msg", fragment.KindAdded, s, ""))
	}
	return out
}

func TestBump(t *testing.T) {
	cases := []struct {
		name    string
		latest  string
		entries []*fragment.Entry
		want    string
	}{
		{"no entries bumps patch", "v1.4.0", nil, "v1.4.1"},
		{"patch only", "v1.4.0", entries(fragment.SeverityPatch), "v1.4.1"},
		{"minor wins over patch", "v1.4.0", entries(fragment.SeverityPatch, fragment.SeverityMinor), "v1.5.0"},
		{"major wins over all", "v1.4.9", entries(fragment.SeverityPatch, fragment.SeverityMinor, fragment.SeverityMajor), "v2.0.0"},
		{"bootstrap from 0.0.0", "v0.0.0", entries(fragment.SeverityMinor), "v0.1.0"},
		{"preserves missing v prefix", "1.4.0", entries(fragment.SeverityMajor), "2.0.0"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got, err := Bump(c.latest, c.entries)
			if err != nil {
				t.Fatalf("Bump: %v", err)
			}
			if got != c.want {
				t.Errorf("Bump(%q, %v) = %q, want %q", c.latest, c.entries, got, c.want)
			}
		})
	}
}

func TestGreaterThan(t *testing.T) {
	cases := []struct {
		a, b string
		want bool
	}{
		{"v1.5.0", "v1.4.0", true},
		{"v1.4.0", "v1.5.0", false},
		{"v1.4.0", "v1.4.0", false},
		{"1.5.0", "v1.4.0", true},
	}
	for _, c := range cases {
		got, err := GreaterThan(c.a, c.b)
		if err != nil {
			t.Fatalf("GreaterThan(%q, %q): %v", c.a, c.b, err)
		}
		if got != c.want {
			t.Errorf("GreaterThan(%q, %q) = %v, want %v", c.a, c.b, got, c.want)
		}
	}
}

func TestNextVersionOnTagClean(t *testing.T) {
	got, err := NextVersion(Inputs{LatestVersion: "v1.4.0", OnLatestTag: true, Dirty: false})
	if err != nil {
		t.Fatalf("NextVersion: %v", err)
	}
	if got != "v1.4.0" {
		t.Errorf("NextVersion() = %q, want v1.4.0", got)
	}
}

func TestNextVersionOnTagDirty(t *testing.T) {
	got, err := NextVersion(Inputs{LatestVersion: "v1.4.0", OnLatestTag: true, Dirty: true})
	if err != nil {
		t.Fatalf("NextVersion: %v", err)
	}
	if got != "v1.4.0-dirty" {
		t.Errorf("NextVersion() = %q, want v1.4.0-dirty", got)
	}
}

func TestNextVersionNotOnTagNoPendingEntries(t *testing.T) {
	got, err := NextVersion(Inputs{
		LatestVersion: "v1.5.0",
		OnLatestTag:   false,
		ShortSHA:      "deadbeef",
	})
	if err != nil {
		t.Fatalf("NextVersion: %v", err)
	}
	if got != "v1.5.1-pending-deadbeef" {
		t.Errorf("NextVersion() = %q, want v1.5.1-pending-deadbeef", got)
	}
}

func TestNextVersionNotOnTagWithPendingEntries(t *testing.T) {
	got, err := NextVersion(Inputs{
		LatestVersion: "v1.5.0",
		OnLatestTag:   false,
		ShortSHA:      "abc123",
		Entries:       entries(fragment.SeverityMinor),
	})
	if err != nil {
		t.Fatalf("NextVersion: %v", err)
	}
	if got != "v1.6.0-pending-abc123" {
		t.Errorf("NextVersion() = %q, want v1.6.0-pending-abc123", got)
	}
}

func TestNextVersionNotOnTagDirty(t *testing.T) {
	got, err := NextVersion(Inputs{
		LatestVersion: "v1.5.0",
		OnLatestTag:   false,
		Dirty:         true,
		ShortSHA:      "deadbeef",
		Entries:       entries(fragment.SeverityMajor),
	})
	if err != nil {
		t.Fatalf("NextVersion: %v", err)
	}
	if got != "v2.0.0-pending-deadbeef-dirty" {
		t.Errorf("NextVersion() = %q, want v2.0.0-pending-deadbeef-dirty", got)
	}
}

func TestNextVersionPreservesNoVPrefix(t *testing.T) {
	got, err := NextVersion(Inputs{
		LatestVersion: "0.1.1",
		OnLatestTag:   false,
		ShortSHA:      "deadbeef",
	})
	if err != nil {
		t.Fatalf("NextVersion: %v", err)
	}
	if got != "0.1.2-pending-deadbeef" {
		t.Errorf("NextVersion() = %q, want 0.1.2-pending-deadbeef", got)
	}
}

func TestHighestSeverity(t *testing.T) {
	if got := HighestSeverity(nil); got != "" {
		t.Errorf("HighestSeverity(nil) = %q, want empty", got)
	}
	got := HighestSeverity(entries(fragment.SeverityPatch, fragment.SeverityMajor, fragment.SeverityMinor))
	if got != fragment.SeverityMajor {
		t.Errorf("HighestSeverity() = %q, want major", got)
	}
}
