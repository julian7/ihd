package command

import (
	"context"
	"fmt"

	"github.com/urfave/cli/v3"

	"ihavedone.com/ihd/internal/changelog"
	"ihavedone.com/ihd/internal/config"
	"ihavedone.com/ihd/internal/fragment"
	"ihavedone.com/ihd/internal/gitutil"
	"ihavedone.com/ihd/internal/versionutil"
)

func nextVersionCommand() *cli.Command {
	return &cli.Command{
		Name:    "next-version",
		Aliases: []string{"next"},
		Usage:   "suggest the next version, based on pending changelog entries and git state",
		Flags: []cli.Flag{
			&changelogFlag,
		},
		Action: runNextVersion,
	}
}

func runNextVersion(ctx context.Context, cmd *cli.Command) error {
	if !gitutil.IsRepo(ctx, ".") {
		return fmt.Errorf("not a git repository")
	}

	cfg, err := config.Load(".")
	if err != nil {
		return err
	}

	doc, err := readChangelogOrPreamble(cmd.String("changelog"), cfg)
	if err != nil {
		return err
	}
	latest, hasLatest := changelog.LatestVersion(doc)
	if !hasLatest {
		latest = cfg.DefaultBaseVersion
	}

	entries, err := fragment.LoadAll(unreleasedDir(cmd.String("changes-dir")))
	if err != nil {
		return err
	}

	onTag, err := gitutil.TagPointsAtHead(ctx, ".", latest)
	if err != nil {
		return err
	}
	clean, err := gitutil.IsClean(ctx, ".")
	if err != nil {
		return err
	}
	sha, err := gitutil.ShortHead(ctx, ".")
	if err != nil {
		return err
	}

	next, err := versionutil.NextVersion(versionutil.Inputs{
		LatestVersion: latest,
		OnLatestTag:   onTag,
		Dirty:         !clean,
		ShortSHA:      sha,
		Entries:       entries,
	})
	if err != nil {
		return err
	}

	fmt.Fprintln(cmd.Writer, next)
	return nil
}
