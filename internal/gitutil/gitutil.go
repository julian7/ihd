package gitutil

import (
	"bytes"
	"context"
	"fmt"
	"os/exec"
	"strings"
)

const NameStatusColumns = 2

func run(ctx context.Context, dir string, args ...string) (string, error) {
	cmd := exec.CommandContext(ctx, "git", args...)
	cmd.Dir = dir
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		return "", fmt.Errorf("git %s: %w: %s", strings.Join(args, " "), err, strings.TrimSpace(stderr.String()))
	}
	return stdout.String(), nil
}

// IsRepo reports whether dir is inside a git working tree.
func IsRepo(ctx context.Context, dir string) bool {
	_, err := run(ctx, dir, "rev-parse", "--is-inside-work-tree")
	return err == nil
}

// Identity returns "Name <email>" from git config, or "" if either
// user.name or user.email is unset.
func Identity(ctx context.Context, dir string) string {
	name, err := run(ctx, dir, "config", "user.name")
	if err != nil {
		return ""
	}
	email, err := run(ctx, dir, "config", "user.email")
	if err != nil {
		return ""
	}
	name = strings.TrimSpace(name)
	email = strings.TrimSpace(email)
	if name == "" || email == "" {
		return ""
	}
	return fmt.Sprintf("%s <%s>", name, email)
}

// TagPointsAtHead reports whether tag exists and resolves to the same
// commit as HEAD. A non-existent tag is not an error; it simply reports false.
func TagPointsAtHead(ctx context.Context, dir, tag string) (bool, error) {
	tagSHA, err := run(ctx, dir, "rev-list", "-n", "1", tag)
	if err != nil {
		//nolint:nilerr // a tag that doesn't exist yet just means "not at that tag", not a real error
		return false, nil
	}
	headSHA, err := run(ctx, dir, "rev-list", "-n", "1", "HEAD")
	if err != nil {
		return false, fmt.Errorf("resolve HEAD: %w", err)
	}
	return strings.TrimSpace(tagSHA) == strings.TrimSpace(headSHA), nil
}

// IsClean reports whether the working tree has no uncommitted changes.
func IsClean(ctx context.Context, dir string) (bool, error) {
	out, err := run(ctx, dir, "status", "--porcelain")
	if err != nil {
		return false, err
	}
	return strings.TrimSpace(out) == "", nil
}

// ShortHead returns the abbreviated HEAD commit SHA.
func ShortHead(ctx context.Context, dir string) (string, error) {
	out, err := run(ctx, dir, "rev-parse", "--short", "HEAD")
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(out), nil
}

// AddedFiles returns paths, relative to dir, of files added under pathspec
// between base and HEAD.
func AddedFiles(ctx context.Context, dir, base, pathspec string) ([]string, error) {
	out, err := run(ctx, dir, "diff", "--name-status", "--diff-filter=A", base+"...HEAD", "--", pathspec)
	if err != nil {
		return nil, err
	}
	out = strings.TrimSpace(out)
	if out == "" {
		return nil, nil
	}

	var files []string
	for line := range strings.SplitSeq(out, "\n") {
		parts := strings.SplitN(line, "\t", NameStatusColumns)
		if len(parts) == NameStatusColumns {
			files = append(files, parts[1])
		}
	}
	return files, nil
}
