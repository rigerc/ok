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

var editCmd = &cobra.Command{
	Use:     "edit [cmd]",
	Aliases: []string{"ed"},
	Short:   "Edit a wrapper command in the Taskfile",
	Args:    cobra.MaximumNArgs(1),
	RunE:    executeEdit,
}

func executeEdit(_ *cobra.Command, args []string) error {
	if taskfilePath == "" {
		return fmt.Errorf("no Taskfile found; use -t to specify one")
	}

	name, err := commandNameFromEditArgs(args)
	if err != nil {
		return err
	}
	if name == "" {
		selected, ok, err := promptCommandToEdit(taskfilePath)
		if err != nil {
			return err
		}
		if !ok {
			return nil
		}
		name = selected
	}

	spec, err := taskfile.ReadCommandSpec(taskfilePath, name)
	if err != nil {
		return fmt.Errorf("read command: %w", err)
	}
	updated, ok, err := promptCommandEdit(spec)
	if err != nil {
		return err
	}
	if !ok {
		return nil
	}
	if err := taskfile.UpdateCommand(taskfilePath, name, updated); err != nil {
		return fmt.Errorf("edit command: %w", err)
	}
	fmt.Printf("Updated %s\n", strings.TrimSpace(updated.Name))
	return nil
}

func commandNameFromEditArgs(args []string) (string, error) {
	if len(args) > 1 {
		return "", fmt.Errorf("edit accepts at most one command name")
	}
	if len(args) == 0 {
		return "", nil
	}
	return strings.TrimSpace(args[0]), nil
}

func promptCommandToEdit(path string) (string, bool, error) {
	specs, err := taskfile.ListCommandSpecs(path)
	if err != nil {
		return "", false, fmt.Errorf("read Taskfile: %w", err)
	}
	options := commandSpecOptions(specs)
	if len(options) == 0 {
		return "", false, fmt.Errorf("no editable wrapper commands found")
	}

	var selected string
	form := huh.NewForm(
		huh.NewGroup(
			huh.NewSelect[string]().
				Title("Command to edit").
				Options(options...).Value(&selected),
		),
	).WithTheme(huh.ThemeFunc(OkTheme))

	if err := form.Run(); err != nil {
		if errors.Is(err, huh.ErrUserAborted) {
			return "", false, nil
		}
		return "", false, err
	}
	return selected, true, nil
}

func commandSpecOptions(specs []taskfile.CommandSpec) []huh.Option[string] {
	options := make([]huh.Option[string], 0, len(specs))
	for _, spec := range specs {
		options = append(options, huh.NewOption(formatCommandSpecOption(spec), spec.Name))
	}
	return options
}

func formatCommandSpecOption(spec taskfile.CommandSpec) string {
	label := spec.Name
	if spec.Desc != "" {
		label += " — " + spec.Desc
	}
	return label
}

func promptCommandEdit(spec taskfile.CommandSpec) (taskfile.CommandSpec, bool, error) {
	confirmed := true
	form := huh.NewForm(
		huh.NewGroup(
			huh.NewInput().
				Title("Command name").
				Description("Renaming also renames matching _<cmd>:pre and _<cmd>:post hooks").
				Value(&spec.Name).
				Validate(requiredString("command name")),
			huh.NewInput().
				Title("Shell command").
				Description("Blank resets to '<name> {{.CLI_ARGS}}'; missing CLI_ARGS is appended").
				Value(&spec.Command),
			huh.NewInput().
				Title("Description").
				Description("Blank resets to the standard wrapper description").
				Value(&spec.Desc),
			huh.NewConfirm().
				Title("Save changes?").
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
	rootCmd.AddCommand(editCmd)
}
