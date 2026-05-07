package cmd

import (
	"fmt"
	"strings"

	"github.com/rigerc/ok/internal/taskfile"
	"github.com/spf13/cobra"
)

var completionCmd = &cobra.Command{
	Use:   "completion [bash|zsh|fish|powershell]",
	Short: "Generate shell completion scripts",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		switch args[0] {
		case "bash":
			return rootCmd.GenBashCompletion(cmd.OutOrStdout())
		case "zsh":
			return rootCmd.GenZshCompletion(cmd.OutOrStdout())
		case "fish":
			return rootCmd.GenFishCompletion(cmd.OutOrStdout(), true)
		case "powershell":
			return rootCmd.GenPowerShellCompletion(cmd.OutOrStdout())
		default:
			return fmt.Errorf("unsupported shell %q", args[0])
		}
	},
}

func completeTaskNames(_ *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {
	if len(args) > 0 {
		return nil, cobra.ShellCompDirectiveNoFileComp
	}

	path, err := taskfile.DiscoverWithOptions(taskfile.DiscoverOptions{
		Override: taskfileFlag,
		Dir:      taskfileDirFlag,
		Global:   globalTaskfileFlag,
	})
	if err != nil {
		return nil, cobra.ShellCompDirectiveNoFileComp
	}
	tasks, err := taskfile.ListTasksWithOptions(path, taskfile.ListOptions{
		Dir:    taskfileDirFlag,
		Global: globalTaskfileFlag,
	})
	if err != nil {
		return nil, cobra.ShellCompDirectiveNoFileComp
	}

	matches := []string{}
	for _, task := range tasks {
		if matchesCompletion(task, toComplete) {
			matches = append(matches, task.Name+"\t"+task.Desc)
		}
	}
	return matches, cobra.ShellCompDirectiveNoFileComp
}

func matchesCompletion(task taskfile.Task, prefix string) bool {
	if strings.HasPrefix(task.Name, prefix) {
		return true
	}
	for _, alias := range task.Aliases {
		if strings.HasPrefix(alias, prefix) {
			return true
		}
	}
	return false
}

func init() {
	completionCmd.ValidArgs = []string{"bash", "zsh", "fish", "powershell"}
	completionCmd.ValidArgsFunction = cobra.FixedCompletions(completionCmd.ValidArgs, cobra.ShellCompDirectiveNoFileComp)
	rootCmd.ValidArgsFunction = completeTaskNames
	runCmd.ValidArgsFunction = completeTaskNames
	rootCmd.AddCommand(completionCmd)
}
