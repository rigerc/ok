package cmd

import (
	"errors"
	"fmt"
	"os"

	huh "charm.land/huh/v2"
	"charm.land/lipgloss/v2"
	"github.com/spf13/cobra"
)

var genExampleCmd = &cobra.Command{
	Use:   "gen-example",
	Short: "Write an example Taskfile.yml to the current directory",
	RunE: func(cmd *cobra.Command, _ []string) error {
		if exampleTaskfileBytes == nil {
			return fmt.Errorf("embedded Taskfile not available")
		}

		const target = "Taskfile.yml"
		_, statErr := os.Stat(target)
		exists := statErr == nil

		title := "Write " + target + " to current directory?"
		if exists {
			title = target + " already exists. Overwrite?"
		}

		var confirmed bool
		if err := huh.NewForm(
			huh.NewGroup(
				huh.NewConfirm().
					Title(title).
					WithButtonAlignment(lipgloss.Left).
					Value(&confirmed),
			),
		).WithTheme(huh.ThemeFunc(OkTheme)).Run(); err != nil {
			if errors.Is(err, huh.ErrUserAborted) {
				return nil
			}
			return err
		}
		if !confirmed {
			return nil
		}

		if err := os.WriteFile(target, exampleTaskfileBytes, 0644); err != nil {
			return fmt.Errorf("write %s: %w", target, err)
		}

		fmt.Fprintf(cmd.OutOrStdout(), "Wrote %s\n", target)
		return nil
	},
}
