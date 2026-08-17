package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadDefaultsWhenNoFile(t *testing.T) {
	dir := t.TempDir()
	cfg, err := Load(dir)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if cfg.Preamble != DefaultPreamble {
		t.Errorf("Preamble = %q, want default", cfg.Preamble)
	}
	if cfg.EmptyReleaseMessage != DefaultEmptyReleaseMessage {
		t.Errorf("EmptyReleaseMessage = %q, want default", cfg.EmptyReleaseMessage)
	}
	if cfg.DateFormat != DefaultDateFormat {
		t.Errorf("DateFormat = %q, want default", cfg.DateFormat)
	}
	if cfg.DefaultBaseVersion != DefaultBaseVersion {
		t.Errorf("DefaultBaseVersion = %q, want default", cfg.DefaultBaseVersion)
	}
	if cfg.TypeHeadingTemplate != DefaultTypeHeadingTemplate {
		t.Errorf("TypeHeadingTemplate = %q, want default", cfg.TypeHeadingTemplate)
	}
	if cfg.ReleaseLinkTemplate != "" {
		t.Errorf("TagLinkTemplate should default to empty")
	}
	if cfg.ChangelogPath != DefaultChangelogPath {
		t.Errorf("ChangelogPath = %q, want default", cfg.ChangelogPath)
	}
	if cfg.ChangesDir != DefaultChangesDir {
		t.Errorf("ChangesDir = %q, want default", cfg.ChangesDir)
	}
}

func TestLoadPartialOverride(t *testing.T) {
	dir := t.TempDir()
	writeConfig(t, dir, ".changes/config.yaml", `
empty_release_message: "Nothing to see here"
type_heading_template: "## {type}"
`)

	cfg, err := Load(dir)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if cfg.EmptyReleaseMessage != "Nothing to see here" {
		t.Errorf("EmptyReleaseMessage = %q, want override", cfg.EmptyReleaseMessage)
	}
	if cfg.TypeHeadingTemplate != "## {type}" {
		t.Errorf("TypeHeadingTemplate = %q, want override", cfg.TypeHeadingTemplate)
	}
	if cfg.DateFormat != DefaultDateFormat {
		t.Errorf("DateFormat should keep default, got %q", cfg.DateFormat)
	}
}

func TestLoadSearchOrder(t *testing.T) {
	dir := t.TempDir()
	writeConfig(t, dir, "ihd.yaml", `default_base_version: "v9.9.9"`)
	writeConfig(t, dir, ".ihd.yaml", `default_base_version: "v1.0.0"`)
	writeConfig(t, dir, ".changes/config.yaml", `default_base_version: "v2.0.0"`)

	cfg, err := Load(dir)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if cfg.DefaultBaseVersion != "v1.0.0" {
		t.Errorf("DefaultBaseVersion = %q, want v1.0.0 (highest priority file)", cfg.DefaultBaseVersion)
	}
}

func TestTagLink(t *testing.T) {
	cfg := defaults()
	if got := cfg.ReleaseLink("v1.2.3"); got != "" {
		t.Errorf("TagLink with no template = %q, want empty", got)
	}

	cfg.ReleaseLinkTemplate = "https://example.com/releases/tag/{version}"
	if got, want := cfg.ReleaseLink("v1.2.3"), "https://example.com/releases/tag/v1.2.3"; got != want {
		t.Errorf("TagLink = %q, want %q", got, want)
	}
}

func TestTypeHeading(t *testing.T) {
	cfg := defaults()
	if got, want := cfg.TypeHeading("Added"), "### Added"; got != want {
		t.Errorf("TypeHeading (default) = %q, want %q", got, want)
	}

	cfg.TypeHeadingTemplate = "**{type}**"
	if got, want := cfg.TypeHeading("Security"), "**Security**"; got != want {
		t.Errorf("TypeHeading (override) = %q, want %q", got, want)
	}
}

func writeConfig(t *testing.T, dir, rel, content string) {
	t.Helper()
	path := filepath.Join(dir, rel)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatalf("write %s: %v", path, err)
	}
}
