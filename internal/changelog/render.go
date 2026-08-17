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

	byType := make(map[fragment.Type][]*fragment.Entry)
	for _, e := range entries {
		byType[e.Type] = append(byType[e.Type], e)
	}

	var blocks []string
	for _, k := range fragment.TypeOrder() {
		es := byType[k]
		if len(es) == 0 {
			continue
		}
		var b strings.Builder
		b.WriteString(cfg.TypeHeading(string(k)))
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
