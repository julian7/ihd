package config

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"gopkg.in/yaml.v3"
)

const DefaultPreamble = `# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).
`

const (
	DefaultBaseVersion         = "v0.0.0"
	DefaultChangelogPath       = "CHANGELOG.md"
	DefaultChangesDir          = ".changes"
	DefaultDateFormat          = "January 2, 2006"
	DefaultEmptyReleaseMessage = "No notable changes"
	DefaultTypeHeadingTemplate = "### {type}"
)

// Config holds settings that affect changelog rendering and version
// suggestion, overridable via one of the files in searchPaths.
type Config struct {
	ChangelogPath       string `yaml:"changelog_path"`
	ChangesDir          string `yaml:"changes_dir"`
	DateFormat          string `yaml:"date_format"`
	DefaultBaseVersion  string `yaml:"default_base_version"`
	EmptyReleaseMessage string `yaml:"empty_release_message"`
	TypeHeadingTemplate string `yaml:"type_heading_template"`
	Preamble            string `yaml:"preamble"`
	ReleaseLinkTemplate string `yaml:"release_link_template"`
}

func defaults() *Config {
	return &Config{
		ChangelogPath:       DefaultChangelogPath,
		ChangesDir:          DefaultChangesDir,
		DateFormat:          DefaultDateFormat,
		DefaultBaseVersion:  DefaultBaseVersion,
		EmptyReleaseMessage: DefaultEmptyReleaseMessage,
		TypeHeadingTemplate: DefaultTypeHeadingTemplate,
		Preamble:            DefaultPreamble,
		ReleaseLinkTemplate: "",
	}
}

// Load loads configuration file from provided directory.
func Load(dir string) (*Config, error) {
	cfg := defaults()

	searchPaths := []string{
		".ihd.yaml",
		".ihd.yml",
		"ihd.yaml",
		"ihd.yml",
		filepath.Join(".changes", "config.yaml"),
		filepath.Join(".changes", "config.yml"),
		filepath.Join(".config", "ihd.yaml"),
		filepath.Join(".config", "ihd.yml"),
	}

	for _, rel := range searchPaths {
		path := filepath.Join(dir, rel)
		data, err := os.ReadFile(path)
		if err != nil {
			if os.IsNotExist(err) {
				continue
			}
			return nil, fmt.Errorf("read config %s: %w", path, err)
		}

		if err = yaml.Unmarshal(data, &cfg); err != nil {
			return nil, fmt.Errorf("parse config %s: %w", path, err)
		}
		return cfg, nil
	}

	return cfg, nil
}

// ReleaseLink expands ReleaseLinkTemplate for version, replacing the "{version}"
// placeholder.
func (c *Config) ReleaseLink(version string) string {
	if c.ReleaseLinkTemplate == "" {
		return ""
	}
	return strings.ReplaceAll(c.ReleaseLinkTemplate, "{version}", version)
}

// TypeHeading expands TypeHeadingTemplate for type (e.g. "Added"),
// replacing the "{type}" placeholder.
func (c *Config) TypeHeading(changeType string) string {
	return strings.ReplaceAll(c.TypeHeadingTemplate, "{type}", changeType)
}
