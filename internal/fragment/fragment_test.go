package fragment

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestParseKind(t *testing.T) {
	cases := []struct {
		in      string
		want    Kind
		wantErr bool
	}{
		{"Added", KindAdded, false},
		{"added", KindAdded, false},
		{"SECURITY", KindSecurity, false},
		{"Bogus", "", true},
		{"", "", true},
	}
	for _, c := range cases {
		got, err := ParseKind(c.in)
		if c.wantErr {
			if err == nil {
				t.Errorf("ParseKind(%q): expected error, got %q", c.in, got)
			}
			continue
		}
		if err != nil {
			t.Errorf("ParseKind(%q): unexpected error: %v", c.in, err)
		}
		if got != c.want {
			t.Errorf("ParseKind(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}

func TestParseSeverity(t *testing.T) {
	cases := []struct {
		in      string
		want    Severity
		wantErr bool
	}{
		{"patch", SeverityPatch, false},
		{"MINOR", SeverityMinor, false},
		{"Major", SeverityMajor, false},
		{"critical", "", true},
	}
	for _, c := range cases {
		got, err := ParseSeverity(c.in)
		if c.wantErr {
			if err == nil {
				t.Errorf("ParseSeverity(%q): expected error", c.in)
			}
			continue
		}
		if err != nil {
			t.Errorf("ParseSeverity(%q): unexpected error: %v", c.in, err)
		}
		if got != c.want {
			t.Errorf("ParseSeverity(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}

func TestSeverityRank(t *testing.T) {
	if SeverityPatch.Rank() >= SeverityMinor.Rank() {
		t.Fatalf("patch should rank below minor")
	}
	if SeverityMinor.Rank() >= SeverityMajor.Rank() {
		t.Fatalf("minor should rank below major")
	}
	if Severity("").Rank() >= SeverityPatch.Rank() {
		t.Fatalf("empty severity should rank below patch")
	}
}

func TestSlugify(t *testing.T) {
	cases := map[string]string{
		"Add widget support!": "add-widget-support",
		"  --- ":              "entry",
		"":                    "entry",
		"日本語 message":         "message",
		"already-a-slug":      "already-a-slug",
	}
	for in, want := range cases {
		if got := Slugify(in); got != want {
			t.Errorf("Slugify(%q) = %q, want %q", in, got, want)
		}
	}

	var long strings.Builder
	for range 100 {
		long.WriteString("a")
	}
	got := Slugify(long.String())
	if len(got) > slugMaxLen {
		t.Errorf("Slugify did not cap length: got %d chars", len(got))
	}
}

func TestGenerateFilename(t *testing.T) {
	now := time.Date(2026, 8, 13, 15, 12, 4, 0, time.UTC)
	got := GenerateFilename(now, "Add widget support")
	want := "20260813151204-add-widget-support.yaml"
	if got != want {
		t.Errorf("GenerateFilename() = %q, want %q", got, want)
	}
}

func TestEntryValidate(t *testing.T) {
	valid := New("msg", KindAdded, SeverityMinor, "")
	if err := valid.Validate(); err != nil {
		t.Errorf("expected valid entry, got error: %v", err)
	}

	noMessage := New("", KindAdded, SeverityMinor, "")
	if err := noMessage.Validate(); err == nil {
		t.Errorf("expected error for empty message")
	}

	badKind := New("msg", Kind("Bogus"), SeverityMinor, "")
	if err := badKind.Validate(); err == nil {
		t.Errorf("expected error for bad kind")
	}

	badSeverity := New("msg", KindAdded, Severity("bogus"), "")
	if err := badSeverity.Validate(); err == nil {
		t.Errorf("expected error for bad severity")
	}
}

func TestSaveLoadRoundTrip(t *testing.T) {
	dir := t.TempDir()
	now := time.Date(2026, 8, 13, 15, 12, 4, 0, time.UTC)
	e := New("Add widget support", KindAdded, SeverityMinor, "Jane Doe <jane@example.com>")

	path, err := Save(dir, e, now)
	if err != nil {
		t.Fatalf("Save: %v", err)
	}
	wantPath := filepath.Join(dir, "20260813151204-add-widget-support.yaml")
	if path != wantPath {
		t.Errorf("Save path = %q, want %q", path, wantPath)
	}

	loaded, err := Load(path)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if loaded.Message != e.Message || loaded.Kind != e.Kind || loaded.Severity != e.Severity || loaded.Author != e.Author {
		t.Errorf("round trip mismatch: got %+v, want %+v", loaded, e)
	}
	if loaded.Filename != path {
		t.Errorf("loaded.Filename = %q, want %q", loaded.Filename, path)
	}
}

func TestSaveOmitsEmptyAuthor(t *testing.T) {
	dir := t.TempDir()
	now := time.Date(2026, 8, 13, 15, 12, 4, 0, time.UTC)
	e := New("No override applied", KindFixed, SeverityPatch, "")

	path, err := Save(dir, e, now)
	if err != nil {
		t.Fatalf("Save: %v", err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	if strings.Contains(string(data), "author:") {
		t.Errorf("expected no author: key in file, got:\n%s", data)
	}
}

func TestLoadAllSortedAndMissingDir(t *testing.T) {
	dir := t.TempDir()
	empty, err := LoadAll(filepath.Join(dir, "does-not-exist"))
	if err != nil {
		t.Fatalf("LoadAll on missing dir: unexpected error: %v", err)
	}
	if len(empty) != 0 {
		t.Errorf("LoadAll on missing dir: expected empty slice, got %v", empty)
	}

	times := []time.Time{
		time.Date(2026, 8, 13, 15, 0, 0, 0, time.UTC),
		time.Date(2026, 8, 12, 10, 0, 0, 0, time.UTC),
		time.Date(2026, 8, 14, 9, 0, 0, 0, time.UTC),
	}
	for i, ts := range times {
		e := New("entry", KindAdded, SeverityPatch, "")
		if _, err = Save(dir, e, ts); err != nil {
			t.Fatalf("Save #%d: %v", i, err)
		}
	}

	entries, err := LoadAll(dir)
	if err != nil {
		t.Fatalf("LoadAll: %v", err)
	}
	if len(entries) != 3 {
		t.Fatalf("expected 3 entries, got %d", len(entries))
	}
	for i := 1; i < len(entries); i++ {
		if entries[i-1].Filename > entries[i].Filename {
			t.Errorf("entries not sorted by filename: %q before %q", entries[i-1].Filename, entries[i].Filename)
		}
	}
}

func TestRemove(t *testing.T) {
	dir := t.TempDir()
	e := New("to be removed", KindAdded, SeverityPatch, "")
	path, err := Save(dir, e, time.Now().UTC())
	if err != nil {
		t.Fatalf("Save: %v", err)
	}
	if err = Remove(e); err != nil {
		t.Fatalf("Remove: %v", err)
	}
	if _, err = Load(path); err == nil {
		t.Errorf("expected file to be removed")
	}
}
