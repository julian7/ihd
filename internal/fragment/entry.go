package fragment

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"gopkg.in/yaml.v3"
)

const (
	dirPerm  = 0o755
	filePerm = 0o644
)

// Entry is a single pending changelog fragment.
type Entry struct {
	Message  string   `yaml:"message"`
	Type     Type     `yaml:"type"`
	Severity Severity `yaml:"severity"`
	Author   string   `yaml:"author,omitempty"`
	Filename string   `yaml:"-"`
}

// New builds an Entry from already-parsed fields.
func New(message string, changeType Type, severity Severity, author string) *Entry {
	return &Entry{Message: message, Type: changeType, Severity: severity, Author: author}
}

// Validate checks that the entry has everything required to be rendered.
func (e *Entry) Validate() error {
	if strings.TrimSpace(e.Message) == "" {
		return fmt.Errorf("message must not be empty")
	}
	if _, err := ParseType(string(e.Type)); err != nil {
		return err
	}
	if _, err := ParseSeverity(string(e.Severity)); err != nil {
		return err
	}
	return nil
}

// GenerateFilename builds the "<UTC timestamp>-<slug>.yaml" filename for a new entry.
func GenerateFilename(now time.Time, message string) string {
	return fmt.Sprintf("%s-%s.yaml", now.UTC().Format("20060102150405"), Slugify(message))
}

// Save writes an Entry as YAML under dir using a generated filename, and
// records that path on e.Filename.
func Save(dir string, e *Entry, now time.Time) (string, error) {
	if err := e.Validate(); err != nil {
		return "", err
	}
	if err := os.MkdirAll(dir, dirPerm); err != nil {
		return "", fmt.Errorf("create fragment dir %s: %w", dir, err)
	}
	path := filepath.Join(dir, GenerateFilename(now, e.Message))
	data, marshalErr := yaml.Marshal(e)
	if marshalErr != nil {
		return "", fmt.Errorf("marshal fragment: %w", marshalErr)
	}
	if marshalErr = os.WriteFile(path, data, filePerm); marshalErr != nil {
		return "", fmt.Errorf("write fragment %s: %w", path, marshalErr)
	}
	e.Filename = path
	return path, nil
}

// Load reads and validates a single fragment file.
func Load(path string) (*Entry, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read fragment %s: %w", path, err)
	}
	var e Entry
	if err = yaml.Unmarshal(data, &e); err != nil {
		return nil, fmt.Errorf("parse fragment %s: %w", path, err)
	}
	e.Filename = path
	if err = e.Validate(); err != nil {
		return nil, fmt.Errorf("invalid fragment %s: %w", path, err)
	}
	return &e, nil
}

// LoadAll loads every *.yaml/*.yml fragment in dir, sorted by filename
// (i.e. chronological creation order).
func LoadAll(dir string) ([]*Entry, error) {
	dirEntries, err := os.ReadDir(dir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, fmt.Errorf("read fragment dir %s: %w", dir, err)
	}

	var names []string
	for _, de := range dirEntries {
		if de.IsDir() {
			continue
		}
		if strings.HasSuffix(de.Name(), ".yaml") || strings.HasSuffix(de.Name(), ".yml") {
			names = append(names, de.Name())
		}
	}
	sort.Strings(names)

	entries := make([]*Entry, 0, len(names))
	for _, name := range names {
		e, loadErr := Load(filepath.Join(dir, name))
		if loadErr != nil {
			return nil, loadErr
		}
		entries = append(entries, e)
	}
	return entries, nil
}

// Remove deletes the fragment's backing file. e.Filename must be set
// (i.e. e came from Load/LoadAll/Save).
func Remove(e *Entry) error {
	if e.Filename == "" {
		return fmt.Errorf("fragment %q has no backing file", e.Message)
	}
	return os.Remove(e.Filename)
}
