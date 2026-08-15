package command

import (
	"fmt"
	"os"
	"path/filepath"

	"ihavedone.com/ihd/internal/config"
)

const filePerm = 0o644

func baseRefEnvVars() []string {
	return []string{
		"GITHUB_BASE_REF",
		"CI_MERGE_REQUEST_TARGET_BRANCH_NAME",
		"FORGEJO_BASE_REF",
	}
}

func unreleasedDir(changesDir string) string {
	return filepath.Join(changesDir, "unreleased")
}

func readChangelogOrPreamble(path string, cfg *config.Config) (string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return cfg.Preamble, nil
		}
		return "", fmt.Errorf("read %s: %w", path, err)
	}
	return string(data), nil
}
