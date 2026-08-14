package changelog

import (
	"strings"
)

const versionHeadingMarker = "## ["

// Insert splices section (heading + body) directly above the first existing
// version heading in doc.
func Insert(doc string, section Section) string {
	doc = strings.TrimRight(doc, "\n")
	block := strings.TrimRight(section.Heading+"\n\n"+strings.TrimRight(section.Body, "\n"), "\n")

	var result string
	switch idx := findFirstVersionHeading(doc); {
	case idx != -1:
		result = doc[:idx] + block + "\n\n" + doc[idx:]
	case doc == "":
		result = block
	default:
		result = doc + "\n\n" + block
	}
	return strings.TrimRight(result, "\n") + "\n"
}

// AppendLink appends a version reference-link line to the very bottom of doc.
func AppendLink(doc, version, url string) string {
	doc = strings.TrimRight(doc, "\n")
	line := "[" + version + "]: " + url
	switch {
	case doc == "":
		return line + "\n"
	case isLinkLine(lastLine(doc)):
		return doc + "\n" + line + "\n"
	default:
		return doc + "\n\n" + line + "\n"
	}
}

func lastLine(s string) string {
	if i := strings.LastIndexByte(s, '\n'); i != -1 {
		return s[i+1:]
	}
	return s
}

func isLinkLine(line string) bool {
	return strings.HasPrefix(line, "[") && strings.Contains(line, "]: ")
}

// LatestVersion returns the version from doc's topmost version heading.
func LatestVersion(doc string) (string, bool) {
	idx := findFirstVersionHeading(doc)
	if idx == -1 {
		return "", false
	}
	heading := firstLine(doc[idx:])
	v := versionFromHeading(heading)
	return v, v != ""
}

// ExtractLatest pulls the topmost version section out of doc (heading plus
// body, up to but not including the next version heading), together with
// its matching "[version]: url" footer link line.
func ExtractLatest(doc string) (Section, bool) {
	idx := findFirstVersionHeading(doc)
	if idx == -1 {
		return Section{}, false
	}

	rest := doc[idx:]
	heading := firstLine(rest)
	body := rest[len(heading):]
	body = strings.TrimPrefix(body, "\n")

	if nextIdx := findFirstVersionHeading(body); nextIdx != -1 {
		body = body[:nextIdx]
	}
	body = stripTrailingLinkLines(body)
	body = strings.TrimSpace(body)

	if version := versionFromHeading(heading); version != "" {
		if link := findLink(doc, version); link != "" {
			if body != "" {
				body += "\n\n" + link
			} else {
				body = link
			}
		}
	}

	return Section{Heading: heading, Body: body}, true
}

func findFirstVersionHeading(doc string) int {
	if strings.HasPrefix(doc, versionHeadingMarker) {
		return 0
	}
	sep := "\n" + versionHeadingMarker
	i := strings.Index(doc, sep)
	if i == -1 {
		return -1
	}
	return i + 1
}

func firstLine(s string) string {
	if before, _, ok := strings.Cut(s, "\n"); ok {
		return before
	}
	return s
}

func versionFromHeading(heading string) string {
	start := strings.IndexByte(heading, '[')
	end := strings.IndexByte(heading, ']')
	if start == -1 || end == -1 || end < start {
		return ""
	}
	return heading[start+1 : end]
}

func stripTrailingLinkLines(s string) string {
	trimmed := strings.TrimRight(s, "\n")
	lines := strings.Split(trimmed, "\n")
	end := len(lines)
	for end > 0 && isLinkLine(lines[end-1]) {
		end--
	}
	return strings.Join(lines[:end], "\n")
}

func findLink(doc, version string) string {
	if version == "" {
		return ""
	}
	prefix := "[" + version + "]: "
	for line := range strings.SplitSeq(doc, "\n") {
		if strings.HasPrefix(line, prefix) {
			return line
		}
	}
	return ""
}
