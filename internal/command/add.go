package command

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/urfave/cli/v3"

	"ihavedone.com/ihd/internal/config"
	"ihavedone.com/ihd/internal/fragment"
	"ihavedone.com/ihd/internal/gitutil"
)

func runAdd(ctx context.Context, cmd *cli.Command) error {
	typeStr := cmd.String("type")
	if typeStr == "" {
		return fmt.Errorf("--type is required (Added|Changed|Deprecated|Removed|Fixed|Security)")
	}
	changeType, err := fragment.ParseType(typeStr)
	if err != nil {
		return err
	}

	severityStr := cmd.String("severity")
	if severityStr == "" {
		return fmt.Errorf("--severity is required (patch|minor|major)")
	}
	severity, err := fragment.ParseSeverity(severityStr)
	if err != nil {
		return err
	}

	message := strings.TrimSpace(strings.Join(cmd.StringArgs("message"), " "))
	if message == "" {
		return fmt.Errorf(`message must not be empty; usage: ihd -k <type> -s <severity> "message"`)
	}

	author := cmd.String("author")
	if author == "" {
		author = gitutil.Identity(ctx, ".")
	}

	e := fragment.New(message, changeType, severity, author)

	if cmd.Bool("dry-run") {
		fmt.Fprintf(cmd.Writer, "type: %s\nseverity: %s\nmessage: %s\n", e.Type, e.Severity, e.Message)
		if e.Author != "" {
			fmt.Fprintf(cmd.Writer, "author: %s\n", e.Author)
		}
		return nil
	}

	cfg, err := config.Load(".")
	if err != nil {
		return err
	}

	path, err := fragment.Save(unreleasedDir(cfg.ChangesDir), e, time.Now())
	if err != nil {
		return err
	}
	fmt.Fprintln(cmd.Writer, path)
	return nil
}
