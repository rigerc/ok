package cmd

import (
	"encoding/json"
	"fmt"

	"github.com/rigerc/ok/internal/taskfile"
	"github.com/spf13/cobra"
)

var (
	listJSON bool
	listAll  bool
	listSort string
)

var listCmd = &cobra.Command{
	Use:   "list",
	Short: "List all tasks",
	RunE: func(cmd *cobra.Command, _ []string) error {
		if taskfilePath == "" {
			return fmt.Errorf("no Taskfile found; use -t to specify one")
		}

		tasks, err := taskfile.ListTasksWithOptions(taskfilePath, taskfile.ListOptions{
			All:    listAll,
			Sort:   listSort,
			Dir:    taskfileDirFlag,
			Global: globalTaskfileFlag,
		})
		if err != nil {
			return fmt.Errorf("read Taskfile: %w", err)
		}

		if listJSON {
			enc := json.NewEncoder(cmd.OutOrStdout())
			enc.SetIndent("", "  ")
			return enc.Encode(tasks)
		}

		maxLen := 0
		for _, t := range tasks {
			if len(t.Name) > maxLen {
				maxLen = len(t.Name)
			}
		}
		for _, t := range tasks {
			if t.Desc != "" {
				fmt.Fprintf(cmd.OutOrStdout(), "%-*s  %s\n", maxLen, t.Name, t.Desc)
			} else {
				fmt.Fprintf(cmd.OutOrStdout(), "%s\n", t.Name)
			}
		}
		return nil
	},
}

func init() {
	listCmd.Flags().BoolVar(&listJSON, "json", false, "output as JSON")
	listCmd.Flags().BoolVarP(&listAll, "list-all", "a", false, "include internal tasks")
	listCmd.Flags().StringVar(&listSort, "sort", "", "task listing order: default, alphanumeric, or none")
}
