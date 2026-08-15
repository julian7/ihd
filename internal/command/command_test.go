package command

import (
	"bytes"
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func requireGit(t *testing.T) {
	t.Helper()
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not on PATH")
	}
}

func chdirTemp(t *testing.T) string {
	t.Helper()
	requireGit(t)
	dir := t.TempDir()

	run := func(args ...string) {
		cmd := exec.Command("git", args...)
		cmd.Dir = dir
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v: %s", args, err, out)
		}
	}
	run("init", "-q")
	run("config", "user.name", "Test User")
	run("config", "user.email", "test@example.com")
	run("commit", "--allow-empty", "-q", "-m", "init")

	prev, err := os.Getwd()
	if err != nil {
		t.Fatalf("getwd: %v", err)
	}
	if err = os.Chdir(dir); err != nil {
		t.Fatalf("chdir: %v", err)
	}
	t.Cleanup(func() {
		_ = os.Chdir(prev)
	})
	return dir
}

func run(t *testing.T, args ...string) (string, error) {
	t.Helper()
	cmd := New("test")
	var buf bytes.Buffer
	cmd.Writer = &buf
	cmd.ErrWriter = &buf
	err := cmd.Run(context.Background(), append([]string{"ihd"}, args...))
	return buf.String(), err
}

func TestAddCreatesFragment(t *testing.T) {
	dir := chdirTemp(t)

	out, err := run(t, "-k", "Added", "-s", "minor", "Add widget support")
	if err != nil {
		t.Fatalf("add: %v (%s)", err, out)
	}

	entries, err := os.ReadDir(filepath.Join(dir, ".changes", "unreleased"))
	if err != nil {
		t.Fatalf("read unreleased dir: %v", err)
	}
	if len(entries) != 1 {
		t.Fatalf("expected 1 fragment, got %d", len(entries))
	}
}

func TestAddRejectsEmptyMessage(t *testing.T) {
	chdirTemp(t)
	if _, err := run(t, "-k", "Added", "-s", "minor"); err == nil {
		t.Errorf("expected error for missing message")
	}
}

func TestCheckFailsWithNoBaseRef(t *testing.T) {
	chdirTemp(t)
	if _, err := run(t, "check"); err == nil {
		t.Errorf("expected error when no base ref is available")
	}
}

func TestCheckAllowEmpty(t *testing.T) {
	chdirTemp(t)
	if _, err := run(t, "check", "--base", "HEAD", "--allow-empty"); err != nil {
		t.Errorf("expected --allow-empty to pass with zero new fragments, got: %v", err)
	}
}

func TestReleaseThenLatest(t *testing.T) {
	chdirTemp(t)

	if _, err := run(t, "-k", "Added", "-s", "minor", "Add widget support"); err != nil {
		t.Fatalf("add: %v", err)
	}
	if _, err := run(t, "-k", "Fixed", "-s", "patch", "Fix crash on empty input"); err != nil {
		t.Fatalf("add: %v", err)
	}

	out, err := run(t, "release", "--version", "v0.1.0")
	if err != nil {
		t.Fatalf("release: %v (%s)", err, out)
	}
	if strings.TrimSpace(out) != "v0.1.0" {
		t.Errorf("release printed %q, want v0.1.0", out)
	}

	data, err := os.ReadFile("CHANGELOG.md")
	if err != nil {
		t.Fatalf("read CHANGELOG.md: %v", err)
	}
	changelog := string(data)
	if !strings.Contains(changelog, "## [v0.1.0]") {
		t.Errorf("CHANGELOG.md missing new version heading:\n%s", changelog)
	}
	if !strings.Contains(changelog, "### Added\n\n- Add widget support") {
		t.Errorf("CHANGELOG.md missing Added section:\n%s", changelog)
	}
	if !strings.Contains(changelog, "### Fixed\n\n- Fix crash on empty input") {
		t.Errorf("CHANGELOG.md missing Fixed section:\n%s", changelog)
	}

	remaining, err := os.ReadDir(filepath.Join(".changes", "unreleased"))
	if err != nil {
		t.Fatalf("read unreleased dir: %v", err)
	}
	if len(remaining) != 0 {
		t.Errorf("expected consumed fragments to be removed, found %d left", len(remaining))
	}

	latestOut, err := run(t, "latest")
	if err != nil {
		t.Fatalf("latest: %v (%s)", err, latestOut)
	}
	if !strings.HasPrefix(latestOut, "## [v0.1.0]") {
		t.Errorf("latest output should start with the version heading, got:\n%s", latestOut)
	}
}

func TestReleaseEmptyUsesPlaceholder(t *testing.T) {
	chdirTemp(t)

	out, err := run(t, "release", "--version", "v0.0.1")
	if err != nil {
		t.Fatalf("release: %v (%s)", err, out)
	}

	data, err := os.ReadFile("CHANGELOG.md")
	if err != nil {
		t.Fatalf("read CHANGELOG.md: %v", err)
	}
	if !strings.Contains(string(data), "No notable changes") {
		t.Errorf("expected placeholder message, got:\n%s", data)
	}
}

func TestReleaseMessageSuppressesEmptyPlaceholder(t *testing.T) {
	chdirTemp(t)

	out, err := run(t, "release", "--version", "v0.0.1", "--message", "Housekeeping release, nothing user-facing.")
	if err != nil {
		t.Fatalf("release: %v (%s)", err, out)
	}

	data, err := os.ReadFile("CHANGELOG.md")
	if err != nil {
		t.Fatalf("read CHANGELOG.md: %v", err)
	}
	changelog := string(data)
	if !strings.Contains(changelog, "Housekeeping release, nothing user-facing.") {
		t.Errorf("expected release message in CHANGELOG.md, got:\n%s", changelog)
	}
	if strings.Contains(changelog, "No notable changes") {
		t.Errorf("empty-release placeholder should be suppressed when --message is given, got:\n%s", changelog)
	}
}

func TestReleaseMessageWithEntriesIsSeparateParagraph(t *testing.T) {
	chdirTemp(t)

	if _, err := run(t, "-k", "Added", "-s", "minor", "Add widget support"); err != nil {
		t.Fatalf("add: %v", err)
	}

	out, err := run(t, "release", "--version", "v0.1.0", "--message", "This release focuses on widgets.")
	if err != nil {
		t.Fatalf("release: %v (%s)", err, out)
	}

	data, err := os.ReadFile("CHANGELOG.md")
	if err != nil {
		t.Fatalf("read CHANGELOG.md: %v", err)
	}
	changelog := string(data)
	if !strings.Contains(changelog, "This release focuses on widgets.\n\n### Added") {
		t.Errorf("expected message as its own paragraph before the Added section, got:\n%s", changelog)
	}
}

func TestReleaseDryRunDoesNotTouchFiles(t *testing.T) {
	chdirTemp(t)

	if _, err := run(t, "-k", "Added", "-s", "minor", "Add widget support"); err != nil {
		t.Fatalf("add: %v", err)
	}

	out, err := run(t, "release", "--version", "v0.1.0", "--dry-run")
	if err != nil {
		t.Fatalf("release --dry-run: %v (%s)", err, out)
	}

	if !strings.HasPrefix(out, "## [v0.1.0]") {
		t.Errorf("dry-run output should start with the version heading, got:\n%s", out)
	}
	if !strings.Contains(out, "### Added\n\n- Add widget support") {
		t.Errorf("dry-run output missing rendered Added section, got:\n%s", out)
	}

	if _, err = os.Stat("CHANGELOG.md"); !os.IsNotExist(err) {
		t.Errorf("dry-run must not write CHANGELOG.md, got stat err=%v", err)
	}

	remaining, err := os.ReadDir(filepath.Join(".changes", "unreleased"))
	if err != nil {
		t.Fatalf("read unreleased dir: %v", err)
	}
	if len(remaining) != 1 {
		t.Errorf("dry-run must not consume pending fragments, found %d left, want 1", len(remaining))
	}
}

func TestReleaseDryRunStillValidatesForce(t *testing.T) {
	chdirTemp(t)

	if _, err := run(t, "-k", "Added", "-s", "minor", "First entry"); err != nil {
		t.Fatalf("add: %v", err)
	}
	if _, err := run(t, "release", "--version", "v1.0.0"); err != nil {
		t.Fatalf("first release: %v", err)
	}

	if _, err := run(t, "-k", "Added", "-s", "minor", "Second entry"); err != nil {
		t.Fatalf("add: %v", err)
	}
	if _, err := run(t, "release", "--version", "v1.0.0", "--dry-run"); err == nil {
		t.Errorf("expected dry-run to still fail the not-greater-than-latest check without --force")
	}
}

func TestReleaseRejectsNonGreaterVersionWithoutForce(t *testing.T) {
	chdirTemp(t)

	if _, err := run(t, "-k", "Added", "-s", "minor", "First entry"); err != nil {
		t.Fatalf("add: %v", err)
	}
	if _, err := run(t, "release", "--version", "v1.0.0"); err != nil {
		t.Fatalf("first release: %v", err)
	}

	if _, err := run(t, "-k", "Added", "-s", "minor", "Second entry"); err != nil {
		t.Fatalf("add: %v", err)
	}
	if _, err := run(t, "release", "--version", "v1.0.0"); err == nil {
		t.Errorf("expected re-releasing the same version to fail without --force")
	}
	if _, err := run(t, "release", "--version", "v1.0.0", "--force"); err != nil {
		t.Errorf("expected --force to allow it, got: %v", err)
	}
}

func TestNextVersionOnCleanRepoWithNoTagsOrEntries(t *testing.T) {
	chdirTemp(t)
	out, err := run(t, "next-version")
	if err != nil {
		t.Fatalf("next-version: %v", err)
	}
	if !strings.HasPrefix(strings.TrimSpace(out), "v0.0.1-pending-") {
		t.Errorf("next-version = %q, want v0.0.1-pending-<sha> (default base v0.0.0, no tag for it yet)", out)
	}
}

func TestNextVersionAlias(t *testing.T) {
	chdirTemp(t)
	out1, err := run(t, "next-version")
	if err != nil {
		t.Fatalf("next-version: %v", err)
	}
	out2, err := run(t, "next")
	if err != nil {
		t.Fatalf("next: %v", err)
	}
	if out1 != out2 {
		t.Errorf("next-version and its alias next produced different output: %q vs %q", out1, out2)
	}
}

func TestConfigDrivesChangelogAndChangesDir(t *testing.T) {
	chdirTemp(t)

	cfgContent := "changelog_path: HISTORY.md\nchanges_dir: changelog-fragments\n"
	if err := os.WriteFile(".ihd.yaml", []byte(cfgContent), 0o644); err != nil {
		t.Fatalf("write config: %v", err)
	}

	if _, err := run(t, "-k", "Added", "-s", "minor", "Add widget support"); err != nil {
		t.Fatalf("add: %v", err)
	}

	entries, err := os.ReadDir(filepath.Join("changelog-fragments", "unreleased"))
	if err != nil {
		t.Fatalf("read configured unreleased dir: %v", err)
	}
	if len(entries) != 1 {
		t.Fatalf("expected 1 fragment under configured changes-dir, got %d", len(entries))
	}

	out, err := run(t, "release", "--version", "v0.1.0")
	if err != nil {
		t.Fatalf("release: %v (%s)", err, out)
	}

	if _, err = os.Stat("HISTORY.md"); err != nil {
		t.Errorf("expected release to write configured changelog_path HISTORY.md: %v", err)
	}
	if _, err = os.Stat("CHANGELOG.md"); !os.IsNotExist(err) {
		t.Errorf("release should not have written default CHANGELOG.md, got stat err=%v", err)
	}

	latestOut, err := run(t, "latest")
	if err != nil {
		t.Fatalf("latest: %v (%s)", err, latestOut)
	}
	if !strings.HasPrefix(latestOut, "## [v0.1.0]") {
		t.Errorf("latest output should start with the version heading, got:\n%s", latestOut)
	}
}
