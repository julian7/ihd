package command

import (
	"context"
	"fmt"
	"os"

	"github.com/urfave/cli/v3"

	"ihavedone.com/ihd/internal/changelog"
)

func latestCommand() *cli.Command {
	return &cli.Command{
		Name:  "latest",
		Usage: "extract the newest version section from CHANGELOG.md, for goreleaser/ko/etc.",
		Flags: []cli.Flag{
			&changelogFlag,
			&cli.StringFlag{
				Name:  "output",
				Usage: "write to this file instead of stdout",
			},
		},
		Action: runLatest,
	}
}

func runLatest(ctx context.Context, cmd *cli.Command) error {
	changelogPath := cmd.String("changelog")

	data, err := os.ReadFile(changelogPath)
	if err != nil {
		return fmt.Errorf("read %s: %w", changelogPath, err)
	}

	section, ok := changelog.ExtractLatest(string(data))
	if !ok {
		return fmt.Errorf("%s has no version section yet", changelogPath)
	}

	rendered := section.Heading + "\n\n" + section.Body + "\n"

	output := cmd.String("output")
	if output == "" {
		fmt.Fprint(cmd.Writer, rendered)
		return nil
	}
	if err = os.WriteFile(output, []byte(rendered), filePerm); err != nil {
		return fmt.Errorf("write %s: %w", output, err)
	}
	return nil
}
