package command

import (
	"context"
	"fmt"
	"os"

	"github.com/urfave/cli/v3"

	"ihavedone.com/ihd/internal/config"
	"ihavedone.com/ihd/internal/fragment"
	"ihavedone.com/ihd/internal/gitutil"
)

func checkCommand() *cli.Command {
	return &cli.Command{
		Name:  "check",
		Usage: "verify a new changelog fragment was added since a base ref",
		Flags: []cli.Flag{
			&cli.StringFlag{
				Name:  "base",
				Usage: "base git ref to diff against (default: autodetected from GITHUB_BASE_REF/CI_MERGE_REQUEST_TARGET_BRANCH_NAME/FORGEJO_BASE_REF)",
			},
			&cli.BoolFlag{
				Name:  "allow-empty",
				Usage: "pass even if no new fragment was added",
			},
		},
		Action: runCheck,
	}
}

func runCheck(ctx context.Context, cmd *cli.Command) error {
	envVars := baseRefEnvVars()
	base := cmd.String("base")
	if base == "" {
		for _, envVar := range envVars {
			if v := os.Getenv(envVar); v != "" {
				base = v
				break
			}
		}
	}
	if base == "" {
		return fmt.Errorf("no base ref: pass --base or set one of %v", envVars)
	}

	cfg, err := config.Load(".")
	if err != nil {
		return err
	}

	dir := unreleasedDir(cfg.ChangesDir)

	added, err := gitutil.AddedFiles(ctx, ".", base, dir)
	if err != nil {
		return fmt.Errorf("diff against %s: %w", base, err)
	}

	if len(added) == 0 {
		if cmd.Bool("allow-empty") {
			fmt.Fprintln(cmd.Writer, "no new changelog fragment found; allowed by --allow-empty")
			return nil
		}
		return fmt.Errorf(`no new changelog fragment found under %s since %s; run 'ihd -k <type> -s <severity> "message"'`, dir, base)
	}

	for _, path := range added {
		e, loadErr := fragment.Load(path)
		if loadErr != nil {
			return fmt.Errorf("invalid fragment %s: %w", path, loadErr)
		}
		fmt.Fprintf(cmd.Writer, "%s: [%s/%s] %s\n", path, e.Type, e.Severity, e.Message)
	}
	return nil
}
