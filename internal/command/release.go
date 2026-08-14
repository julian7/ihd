package command

import (
	"context"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/urfave/cli/v3"

	"ihavedone.com/ihd/internal/changelog"
	"ihavedone.com/ihd/internal/config"
	"ihavedone.com/ihd/internal/fragment"
	"ihavedone.com/ihd/internal/versionutil"
)

func releaseCommand() *cli.Command {
	return &cli.Command{
		Name:  "release",
		Usage: "assemble pending fragments into CHANGELOG.md as a new version",
		Flags: []cli.Flag{
			&cli.StringFlag{
				Name:    "version",
				Aliases: []string{"V"},
				Usage:   "version to release as (default: computed from pending entries' severity)",
			},
			&cli.BoolFlag{
				Name:    "force",
				Aliases: []string{"f"},
				Usage:   "allow releasing a version that is not greater than the latest existing one",
			},
			&changelogFlag,
			&cli.StringFlag{
				Name:    "message",
				Aliases: []string{"m"},
				Usage:   "free-form release note, rendered as its own paragraph; suppresses the empty-release message when there are no pending entries",
			},
		},
		Action: runRelease,
	}
}

func runRelease(ctx context.Context, cmd *cli.Command) error {
	changesDir := cmd.String("changes-dir")
	changelogPath := cmd.String("changelog")

	cfg, err := config.Load(".")
	if err != nil {
		return err
	}

	doc, err := readChangelogOrPreamble(changelogPath, cfg)
	if err != nil {
		return err
	}

	entries, err := fragment.LoadAll(unreleasedDir(changesDir))
	if err != nil {
		return err
	}

	latest, hasLatest := changelog.LatestVersion(doc)
	if !hasLatest {
		latest = cfg.DefaultBaseVersion
	}

	version := cmd.String("version")
	if version == "" {
		version, err = versionutil.Bump(latest, entries)
		if err != nil {
			return err
		}
	} else if _, err = versionutil.Parse(version); err != nil {
		return fmt.Errorf("invalid --version %q: %w", version, err)
	}

	if hasLatest && !cmd.Bool("force") {
		greater, greaterErr := versionutil.GreaterThan(version, latest)
		if greaterErr != nil {
			return greaterErr
		}
		if !greater {
			return fmt.Errorf("version %s is not greater than the latest released version %s; pass --force to release it anyway", version, latest)
		}
	}

	section := changelog.Render(version, time.Now(), entries, cfg, cmd.String("message"))

	if cmd.Bool("dry-run") {
		out := section.Heading + "\n\n" + strings.TrimRight(section.Body, "\n") + "\n"
		if link := cfg.ReleaseLink(version); link != "" {
			out += "\n[" + version + "]: " + link + "\n"
		}
		fmt.Fprint(cmd.Writer, out)
		return nil
	}

	doc = changelog.Insert(doc, section)
	if link := cfg.ReleaseLink(version); link != "" {
		doc = changelog.AppendLink(doc, version, link)
	}

	if err = os.WriteFile(changelogPath, []byte(doc), filePerm); err != nil {
		return fmt.Errorf("write %s: %w", changelogPath, err)
	}

	for _, e := range entries {
		if err = fragment.Remove(e); err != nil {
			return fmt.Errorf("remove consumed fragment %s: %w", e.Filename, err)
		}
	}

	fmt.Fprintln(cmd.Writer, version)
	return nil
}
