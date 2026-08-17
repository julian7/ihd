package gitutil

import (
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

func initRepo(t *testing.T) string {
	t.Helper()
	requireGit(t)
	dir := t.TempDir()
	runOrFatal(t, dir, "init", "-q")
	runOrFatal(t, dir, "config", "user.name", "Test User")
	runOrFatal(t, dir, "config", "user.email", "test@example.com")
	runOrFatal(t, dir, "commit", "--allow-empty", "-q", "-m", "init")
	return dir
}

func runOrFatal(t *testing.T, dir string, args ...string) {
	t.Helper()
	if _, err := run(t.Context(), dir, args...); err != nil {
		t.Fatalf("git %v: %v", args, err)
	}
}

func TestIsRepo(t *testing.T) {
	requireGit(t)
	dir := initRepo(t)
	if !IsRepo(t.Context(), dir) {
		t.Errorf("expected %s to be detected as a repo", dir)
	}

	notRepo := t.TempDir()
	if IsRepo(t.Context(), notRepo) {
		t.Errorf("expected %s to NOT be detected as a repo", notRepo)
	}
}

func TestIdentity(t *testing.T) {
	dir := initRepo(t)
	got := Identity(t.Context(), dir)
	want := "Test User <test@example.com>"
	if got != want {
		t.Errorf("Identity() = %q, want %q", got, want)
	}
}

func TestTagPointsAtHead(t *testing.T) {
	dir := initRepo(t)
	runOrFatal(t, dir, "tag", "v1.0.0")

	ok, err := TagPointsAtHead(t.Context(), dir, "v1.0.0")
	if err != nil {
		t.Fatalf("TagPointsAtHead: %v", err)
	}
	if !ok {
		t.Errorf("expected v1.0.0 to point at HEAD")
	}

	ok, err = TagPointsAtHead(t.Context(), dir, "v9.9.9")
	if err != nil {
		t.Fatalf("TagPointsAtHead (missing tag): %v", err)
	}
	if ok {
		t.Errorf("expected missing tag to report false, not an error")
	}

	runOrFatal(t, dir, "commit", "--allow-empty", "-q", "-m", "second")
	ok, err = TagPointsAtHead(t.Context(), dir, "v1.0.0")
	if err != nil {
		t.Fatalf("TagPointsAtHead after new commit: %v", err)
	}
	if ok {
		t.Errorf("expected v1.0.0 to no longer point at HEAD after a new commit")
	}
}

func TestIsClean(t *testing.T) {
	dir := initRepo(t)
	clean, err := IsClean(t.Context(), dir)
	if err != nil {
		t.Fatalf("IsClean: %v", err)
	}
	if !clean {
		t.Errorf("expected freshly committed repo to be clean")
	}

	if err = os.WriteFile(filepath.Join(dir, "dirty.txt"), []byte("x"), 0o644); err != nil {
		t.Fatalf("write: %v", err)
	}
	clean, err = IsClean(t.Context(), dir)
	if err != nil {
		t.Fatalf("IsClean: %v", err)
	}
	if clean {
		t.Errorf("expected repo with an untracked file to be dirty")
	}
}

func TestShortHead(t *testing.T) {
	dir := initRepo(t)
	sha, err := ShortHead(t.Context(), dir)
	if err != nil {
		t.Fatalf("ShortHead: %v", err)
	}
	if len(sha) < 4 {
		t.Errorf("ShortHead() = %q, looks too short", sha)
	}
}

func TestAddedFiles(t *testing.T) {
	dir := initRepo(t)
	base, err := run(t.Context(), dir, "symbolic-ref", "--short", "HEAD")
	if err != nil {
		t.Fatalf("symbolic-ref: %v", err)
	}
	base = strings.TrimSpace(base)
	runOrFatal(t, dir, "checkout", "-q", "-b", "feature")

	unreleased := filepath.Join(dir, ".changes", "unreleased")
	if err = os.MkdirAll(unreleased, 0o755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	if err = os.WriteFile(filepath.Join(unreleased, "entry.yaml"), []byte("message: x\ntype: Added\nseverity: patch\n"), 0o644); err != nil {
		t.Fatalf("write: %v", err)
	}
	runOrFatal(t, dir, "add", ".changes")
	runOrFatal(t, dir, "commit", "-q", "-m", "add entry")

	files, err := AddedFiles(t.Context(), dir, base, ".changes/unreleased")
	if err != nil {
		t.Fatalf("AddedFiles: %v", err)
	}
	if len(files) != 1 || files[0] != ".changes/unreleased/entry.yaml" {
		t.Errorf("AddedFiles() = %v, want [.changes/unreleased/entry.yaml]", files)
	}
}
