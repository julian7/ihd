package changelog

import (
	"fmt"
	"strings"
	"time"

	"ihavedone.com/ihd/internal/config"
	"ihavedone.com/ihd/internal/fragment"
)

// Section is a single version block: a heading and its body.
type Section struct {
	Heading string
	Body    string
}

// Render builds the Section for a release.
func Render(version string, date time.Time, entries []*fragment.Entry, cfg *config.Config, message string) Section {
	heading := fmt.Sprintf("## [%s] - %s", version, date.Format(cfg.DateFormat))

	var paragraphs []string
	if message != "" {
		paragraphs = append(paragraphs, message)
	}

	if len(entries) == 0 {
		if message == "" {
			paragraphs = append(paragraphs, cfg.EmptyReleaseMessage)
		}
		return Section{Heading: heading, Body: strings.Join(paragraphs, "\n\n")}
	}

	byKind := make(map[fragment.Kind][]*fragment.Entry)
	for _, e := range entries {
		byKind[e.Kind] = append(byKind[e.Kind], e)
	}

	var blocks []string
	for _, k := range fragment.KindOrder() {
		es := byKind[k]
		if len(es) == 0 {
			continue
		}
		var b strings.Builder
		b.WriteString(cfg.KindHeading(string(k)))
		b.WriteString("\n\n")
		for _, e := range es {
			b.WriteString("- ")
			b.WriteString(e.Message)
			b.WriteString("\n")
		}
		blocks = append(blocks, strings.TrimRight(b.String(), "\n"))
	}
	paragraphs = append(paragraphs, strings.Join(blocks, "\n\n"))

	return Section{Heading: heading, Body: strings.Join(paragraphs, "\n\n")}
}
