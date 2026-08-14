package command

import (
	"github.com/urfave/cli/v3"
)

// New builds the fully wired ihd root command. version is the tool's own
// build version, reported by the built-in `ihd --version` flag (distinct
// from the `ihd next-version` subcommand).
func New(version string) *cli.Command {
	return &cli.Command{
		Name:    "ihd",
		Usage:   "record and release Keep a Changelog entries",
		Version: version,
		Flags: []cli.Flag{
			&cli.StringFlag{
				Name:    "kind",
				Aliases: []string{"k"},
				Usage:   "Added|Changed|Deprecated|Removed|Fixed|Security (required)",
			},
			&cli.StringFlag{
				Name:    "severity",
				Aliases: []string{"s"},
				Usage:   "patch|minor|major (required)",
			},
			&cli.StringFlag{
				Name:  "author",
				Usage: "override the auto-detected git identity",
			},
			&cli.StringFlag{
				Name:    "changes-dir",
				Aliases: []string{"d"},
				Value:   ".changes",
				Usage:   "directory holding pending changelog fragments",
			},
			&cli.BoolFlag{
				Name:    "dry-run",
				Aliases: []string{"n"},
				Usage:   "print the results instead of writing it",
			},
		},
		Arguments: []cli.Argument{
			&cli.StringArgs{Name: "message", Min: 1, Max: -1},
		},
		Action: runAdd,
		Commands: []*cli.Command{
			checkCommand(),
			releaseCommand(),
			latestCommand(),
			nextVersionCommand(),
		},
	}
}
