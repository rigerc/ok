package cmd

import (
	"errors"
	"fmt"
	"strings"

	huh "charm.land/huh/v2"
	"charm.land/lipgloss/v2"
	"github.com/rigerc/ok/internal/taskfile"
	"github.com/spf13/cobra"
)

var remCmd = &cobra.Command{
	Use:     "rem [cmd...]",
	Aliases: []string{"remove", "rm"},
	Short:   "Remove wrapper commands from the Taskfile",
	Args:    cobra.ArbitraryArgs,
	RunE:    executeRem,
}

func executeRem(_ *cobra.Command, args []string) error {
	if taskfilePath == "" {
		return fmt.Errorf("no Taskfile found; use -t to specify one")
	}

	names, err := commandNamesFromArgs(args)
	if err != nil {
		return err
	}
	if len(names) == 0 {
		selected, ok, err := promptCommandsToRemove(taskfilePath)
		if err != nil {
			return err
		}
		if !ok {
			return nil
		}
		names = selected
	}

	if err := taskfile.RemoveCommands(taskfilePath, names); err != nil {
		return fmt.Errorf("remove commands: %w", err)
	}
	for _, name := range names {
		fmt.Printf("Removed %s\n", strings.TrimSpace(name))
	}
	return nil
}

func commandNamesFromArgs(args []string) ([]string, error) {
	names := make([]string, 0, len(args))
	seen := map[string]struct{}{}
	for _, arg := range args {
		name := strings.TrimSpace(arg)
		if name == "" {
			continue
		}
		if _, ok := seen[name]; ok {
			return nil, fmt.Errorf("duplicate command %q", name)
		}
		seen[name] = struct{}{}
		names = append(names, name)
	}
	return names, nil
}

func promptCommandsToRemove(path string) ([]string, bool, error) {
	tasks, err := taskfile.ListTasksWithOptions(path, taskfile.ListOptions{})
	if err != nil {
		return nil, false, fmt.Errorf("read Taskfile: %w", err)
	}
	options := make([]huh.Option[string], 0, len(tasks))
	for _, task := range tasks {
		label := task.Name
		if task.Desc != "" {
			label += " — " + task.Desc
		}
		options = append(options, huh.NewOption(label, task.Name))
	}
	if len(options) == 0 {
		return nil, false, fmt.Errorf("no removable tasks found")
	}

	var selected []string
	confirmed := true
	form := huh.NewForm(
		huh.NewGroup(
			huh.NewMultiSelect[string]().
				Title("Commands to remove").
				Options(options...).
				Value(&selected).
				Validate(func(values []string) error {
					if len(values) == 0 {
						return fmt.Errorf("select at least one command")
					}
					return nil
				}),
			huh.NewConfirm().
				Title("Remove selected commands and matching hooks?").
				WithButtonAlignment(lipgloss.Left).
				Value(&confirmed),
		),
	).WithTheme(huh.ThemeFunc(OkTheme))

	if err := form.Run(); err != nil {
		if errors.Is(err, huh.ErrUserAborted) {
			return nil, false, nil
		}
		return nil, false, err
	}
	return selected, confirmed, nil
}

func init() {
	rootCmd.AddCommand(remCmd)
}
