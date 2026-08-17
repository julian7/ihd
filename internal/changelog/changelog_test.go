package changelog

import (
	"strings"
	"testing"
	"time"

	"ihavedone.com/ihd/internal/config"
	"ihavedone.com/ihd/internal/fragment"
)

func testConfig() *config.Config {
	cfg, err := config.Load("/nonexistent-so-defaults-apply")
	if err != nil {
		panic(err)
	}
	return cfg
}

func TestRenderOrderingAndOmission(t *testing.T) {
	cfg := testConfig()
	entries := []*fragment.Entry{
		fragment.New("Fix crash on empty input", fragment.TypeFixed, fragment.SeverityPatch, ""),
		fragment.New("Add widget support", fragment.TypeAdded, fragment.SeverityMinor, ""),
		fragment.New("Add second widget", fragment.TypeAdded, fragment.SeverityMinor, ""),
	}
	date := time.Date(2026, 8, 13, 0, 0, 0, 0, time.UTC)

	section := Render("v1.5.0", date, entries, cfg, "")

	wantHeading := "## [v1.5.0] - August 13, 2026"
	if section.Heading != wantHeading {
		t.Errorf("Heading = %q, want %q", section.Heading, wantHeading)
	}

	wantBody := "### Added\n\n- Add widget support\n- Add second widget\n\n### Fixed\n\n- Fix crash on empty input"
	if section.Body != wantBody {
		t.Errorf("Body =\n%s\nwant\n%s", section.Body, wantBody)
	}

	for _, missing := range []string{"### Changed", "### Deprecated", "### Removed", "### Security"} {
		if strings.Contains(section.Body, missing) {
			t.Errorf("body should not contain empty type heading %q", missing)
		}
	}
}

func TestRenderTypeHeadingTemplate(t *testing.T) {
	cfg := testConfig()
	cfg.TypeHeadingTemplate = "**{type}**"
	entries := []*fragment.Entry{
		fragment.New("Add widget support", fragment.TypeAdded, fragment.SeverityMinor, ""),
	}
	section := Render("v1.5.0", time.Now(), entries, cfg, "")
	if !strings.Contains(section.Body, "**Added**") {
		t.Errorf("expected templated heading '**Added**', got:\n%s", section.Body)
	}
	if strings.Contains(section.Body, "### Added") {
		t.Errorf("default '### Added' heading should not appear once templated, got:\n%s", section.Body)
	}
	if strings.Contains(section.Body, "Security") {
		t.Errorf("empty type should not be rendered, got:\n%s", section.Body)
	}
}

func TestRenderEmptyRelease(t *testing.T) {
	cfg := testConfig()
	section := Render("v1.0.1", time.Date(2026, 1, 2, 0, 0, 0, 0, time.UTC), nil, cfg, "")
	if section.Body != cfg.EmptyReleaseMessage {
		t.Errorf("Body = %q, want %q", section.Body, cfg.EmptyReleaseMessage)
	}
}

func TestRenderEmptyReleaseWithMessageSuppressesPlaceholder(t *testing.T) {
	cfg := testConfig()
	section := Render("v1.0.1", time.Now(), nil, cfg, "A quiet release; just housekeeping.")
	if section.Body != "A quiet release; just housekeeping." {
		t.Errorf("Body = %q, want just the message", section.Body)
	}
	if strings.Contains(section.Body, cfg.EmptyReleaseMessage) {
		t.Errorf("empty-release placeholder should be suppressed when a message is given, got:\n%s", section.Body)
	}
}

func TestRenderMessageParagraphWithEntries(t *testing.T) {
	cfg := testConfig()
	entries := []*fragment.Entry{
		fragment.New("Add widget support", fragment.TypeAdded, fragment.SeverityMinor, ""),
	}
	section := Render("v1.5.0", time.Now(), entries, cfg, "This release focuses on widgets.")
	want := "This release focuses on widgets.\n\n### Added\n\n- Add widget support"
	if section.Body != want {
		t.Errorf("Body =\n%q\nwant\n%q", section.Body, want)
	}
}

func TestInsertIntoEmptyDoc(t *testing.T) {
	section := Section{Heading: "## [v1.0.0] - August 13, 2026", Body: "### Added\n- Initial release"}
	got := Insert("", section)
	want := "## [v1.0.0] - August 13, 2026\n\n### Added\n- Initial release\n"
	if got != want {
		t.Errorf("Insert into empty doc =\n%q\nwant\n%q", got, want)
	}
}

func TestInsertAfterPreambleOnly(t *testing.T) {
	preamble := strings.TrimRight(config.DefaultPreamble, "\n")
	section := Section{Heading: "## [v0.1.0] - August 13, 2026", Body: "### Added\n- First entry"}
	got := Insert(preamble, section)

	if !strings.HasPrefix(got, preamble+"\n\n## [v0.1.0]") {
		t.Errorf("expected section right after preamble, got:\n%s", got)
	}
	if !strings.HasSuffix(got, "First entry\n") {
		t.Errorf("expected doc to end right after body, got:\n%q", got)
	}
}

func TestInsertAboveExistingVersions(t *testing.T) {
	existing := "# Changelog\n\nAll notable changes...\n\n## [1.4.0] - July 1, 2026\n\n### Added\n- Initial ihd add command.\n"
	section := Section{Heading: "## [v1.5.0] - August 13, 2026", Body: "### Added\n- Add check command.\n\n### Fixed\n- Fix slug truncation."}

	got := Insert(existing, section)

	if !strings.Contains(got, "## [v1.5.0] - August 13, 2026\n\n### Added\n- Add check command.\n\n### Fixed\n- Fix slug truncation.") {
		t.Errorf("new section not inserted as expected, got:\n%s", got)
	}
	idxNew := strings.Index(got, "## [v1.5.0]")
	idxOld := strings.Index(got, "## [1.4.0]")
	if idxNew == -1 || idxOld == -1 || idxNew > idxOld {
		t.Errorf("expected new version above old version, got:\n%s", got)
	}
	if !strings.Contains(got, "### Fixed\n- Fix slug truncation.\n\n## [1.4.0]") {
		t.Errorf("expected exactly one blank line between new section and old heading, got:\n%s", got)
	}
}

func TestAppendLink(t *testing.T) {
	doc := "# Changelog\n\nbody\n"
	got := AppendLink(doc, "v1.0.0", "https://example.com/tag/v1.0.0")
	want := "# Changelog\n\nbody\n\n[v1.0.0]: https://example.com/tag/v1.0.0\n"
	if got != want {
		t.Errorf("AppendLink =\n%q\nwant\n%q", got, want)
	}

	got2 := AppendLink(got, "v1.1.0", "https://example.com/tag/v1.1.0")
	want2 := want[:len(want)-1] + "\n[v1.1.0]: https://example.com/tag/v1.1.0\n"
	if got2 != want2 {
		t.Errorf("AppendLink (second call) =\n%q\nwant\n%q", got2, want2)
	}
}

func TestLatestVersion(t *testing.T) {
	doc := "# Changelog\n\n## [v1.5.0] - August 13, 2026\n\n### Added\n- x\n"
	v, ok := LatestVersion(doc)
	if !ok || v != "v1.5.0" {
		t.Errorf("LatestVersion() = (%q, %v), want (v1.5.0, true)", v, ok)
	}

	_, ok = LatestVersion("# Changelog\n\nno versions yet\n")
	if ok {
		t.Errorf("expected ok=false when there is no version heading")
	}
}

func TestExtractLatest(t *testing.T) {
	doc := "# Changelog\n\n" +
		"All notable changes...\n\n" +
		"## [v1.5.0] - August 13, 2026\n\n" +
		"### Added\n- Add check command.\n\n### Fixed\n- Fix slug truncation.\n\n" +
		"## [v1.4.0] - July 1, 2026\n\n### Added\n- Initial ihd add command.\n\n" +
		"[v1.5.0]: https://example.com/tag/v1.5.0\n" +
		"[v1.4.0]: https://example.com/tag/v1.4.0\n"

	section, ok := ExtractLatest(doc)
	if !ok {
		t.Fatalf("ExtractLatest: expected ok=true")
	}
	if section.Heading != "## [v1.5.0] - August 13, 2026" {
		t.Errorf("Heading = %q", section.Heading)
	}
	if !strings.Contains(section.Body, "### Added\n- Add check command.") {
		t.Errorf("body missing Added section: %q", section.Body)
	}
	if !strings.Contains(section.Body, "### Fixed\n- Fix slug truncation.") {
		t.Errorf("body missing Fixed section: %q", section.Body)
	}
	if strings.Contains(section.Body, "v1.4.0") {
		t.Errorf("body should not leak the older version's content or link: %q", section.Body)
	}
	if !strings.HasSuffix(section.Body, "[v1.5.0]: https://example.com/tag/v1.5.0") {
		t.Errorf("body should end with the matching footer link, got: %q", section.Body)
	}
}

func TestExtractLatestNoLink(t *testing.T) {
	doc := "# Changelog\n\n## [v1.0.0] - August 13, 2026\n\n### Added\n- x\n"
	section, ok := ExtractLatest(doc)
	if !ok {
		t.Fatalf("ExtractLatest: expected ok=true")
	}
	if strings.Contains(section.Body, "]:") {
		t.Errorf("expected no link line when none is configured/present, got: %q", section.Body)
	}
}

func TestExtractLatestNoVersions(t *testing.T) {
	_, ok := ExtractLatest("# Changelog\n\nnothing here\n")
	if ok {
		t.Errorf("expected ok=false when there are no version headings")
	}
}

func TestLatestVersionSkipsUnreleased(t *testing.T) {
	doc := "# Changelog\n\n## [Unreleased]\n\n### Added\n- something pending\n\n" +
		"## [v1.5.0] - August 13, 2026\n\n### Added\n- x\n"
	v, ok := LatestVersion(doc)
	if !ok || v != "v1.5.0" {
		t.Errorf("LatestVersion() = (%q, %v), want (v1.5.0, true)", v, ok)
	}
}

func TestLatestVersionOnlyUnreleased(t *testing.T) {
	doc := "# Changelog\n\n## [Unreleased]\n\n### Added\n- something pending\n"
	_, ok := LatestVersion(doc)
	if ok {
		t.Errorf("expected ok=false when only an Unreleased section is present")
	}
}

func TestExtractLatestSkipsUnreleased(t *testing.T) {
	doc := "# Changelog\n\n## [Unreleased]\n\n### Added\n- something pending\n\n" +
		"## [v1.5.0] - August 13, 2026\n\n### Added\n- x\n\n" +
		"[v1.5.0]: https://example.com/tag/v1.5.0\n"

	section, ok := ExtractLatest(doc)
	if !ok {
		t.Fatalf("ExtractLatest: expected ok=true")
	}
	if section.Heading != "## [v1.5.0] - August 13, 2026" {
		t.Errorf("Heading = %q, want the first released version, not Unreleased", section.Heading)
	}
	if strings.Contains(section.Body, "something pending") {
		t.Errorf("body should not contain Unreleased entries, got: %q", section.Body)
	}
}

func TestInsertRemovesUnreleasedSection(t *testing.T) {
	existing := "# Changelog\n\n## [Unreleased]\n\n### Added\n- pending change\n\n" +
		"## [v1.4.0] - July 1, 2026\n\n### Added\n- Initial ihd add command.\n"
	section := Section{Heading: "## [v1.5.0] - August 13, 2026", Body: "### Added\n- Add check command."}

	got := Insert(existing, section)

	if strings.Contains(got, "Unreleased") {
		t.Errorf("expected Unreleased section to be removed, got:\n%s", got)
	}
	if strings.Contains(got, "pending change") {
		t.Errorf("expected Unreleased body to be removed, got:\n%s", got)
	}
	idxNew := strings.Index(got, "## [v1.5.0]")
	idxOld := strings.Index(got, "## [v1.4.0]")
	if idxNew == -1 || idxOld == -1 || idxNew > idxOld {
		t.Errorf("expected new version above old version, got:\n%s", got)
	}
}

func TestInsertRemovesUnreleasedSectionAndItsLink(t *testing.T) {
	existing := "# Changelog\n\n## [Unreleased]\n\n### Added\n- pending change\n\n" +
		"## [v1.4.0] - July 1, 2026\n\n### Added\n- Initial ihd add command.\n\n" +
		"[Unreleased]: https://example.com/compare/v1.4.0...HEAD\n" +
		"[v1.4.0]: https://example.com/tag/v1.4.0\n"
	section := Section{Heading: "## [v1.5.0] - August 13, 2026", Body: "### Added\n- Add check command."}

	got := Insert(existing, section)

	if strings.Contains(got, "[Unreleased]:") {
		t.Errorf("expected stale Unreleased footer link to be removed, got:\n%s", got)
	}
	if !strings.Contains(got, "[v1.4.0]: https://example.com/tag/v1.4.0") {
		t.Errorf("expected unrelated footer link to be preserved, got:\n%s", got)
	}
}

func TestInsertWithOnlyUnreleasedSection(t *testing.T) {
	existing := "# Changelog\n\n## [Unreleased]\n\n### Added\n- pending change\n"
	section := Section{Heading: "## [v1.0.0] - August 13, 2026", Body: "### Added\n- Initial release"}

	got := Insert(existing, section)

	want := "# Changelog\n\n## [v1.0.0] - August 13, 2026\n\n### Added\n- Initial release\n"
	if got != want {
		t.Errorf("Insert with only Unreleased section =\n%q\nwant\n%q", got, want)
	}
}
