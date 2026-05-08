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

var addCmd = &cobra.Command{
	Use:   "add [cmd...]",
	Short: "Add wrapper commands to the Taskfile",
	Args:  cobra.ArbitraryArgs,
	RunE:  executeAdd,
}

func executeAdd(_ *cobra.Command, args []string) error {
	if err := ensureTaskfileForAdd(); err != nil {
		return err
	}

	specs, err := commandSpecsFromArgs(args)
	if err != nil {
		return err
	}
	if len(specs) == 0 {
		spec, ok, err := promptCommandSpec()
		if err != nil {
			return err
		}
		if !ok {
			return nil
		}
		specs = []taskfile.CommandSpec{spec}
	}

	if err := taskfile.AddCommands(taskfilePath, specs); err != nil {
		return fmt.Errorf("add commands: %w", err)
	}
	for _, spec := range specs {
		fmt.Printf("Added %s\n", strings.TrimSpace(spec.Name))
	}
	return nil
}

func commandSpecsFromArgs(args []string) ([]taskfile.CommandSpec, error) {
	specs := make([]taskfile.CommandSpec, 0, len(args))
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
		specs = append(specs, taskfile.CommandSpec{Name: name})
	}
	return specs, nil
}

func promptCommandSpec() (taskfile.CommandSpec, bool, error) {
	var spec taskfile.CommandSpec
	confirmed := true
	form := huh.NewForm(
		huh.NewGroup(
			huh.NewInput().
				Title("Command name").
				Description("Task name and APP hook identifier, e.g. gemini").
				Value(&spec.Name).
				Validate(requiredString("command name")),
			huh.NewInput().
				Title("Shell command").
				Description("Defaults to '<name> {{.CLI_ARGS}}' when blank").
				Value(&spec.Command),
			huh.NewInput().
				Title("Description").
				Description("Defaults to a standard wrapper description when blank").
				Value(&spec.Desc),
			huh.NewConfirm().
				Title("Add command?").
				WithButtonAlignment(lipgloss.Left).
				Value(&confirmed),
		),
	).WithTheme(huh.ThemeFunc(OkTheme))

	if err := form.Run(); err != nil {
		if errors.Is(err, huh.ErrUserAborted) {
			return taskfile.CommandSpec{}, false, nil
		}
		return taskfile.CommandSpec{}, false, err
	}
	return spec, confirmed, nil
}

func init() {
	rootCmd.AddCommand(addCmd)
}
