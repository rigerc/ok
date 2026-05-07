package cmd

import (
	"fmt"
	"os"

	"github.com/rigerc/ok/internal/taskfile"
	"github.com/spf13/cobra"
)

var (
	taskfileFlag      string // raw -t flag value
	taskfilePath      string // resolved Taskfile path
	exampleTaskfileBytes []byte
)

// SetExampleTaskfile is called from main to hand off the embedded Taskfile bytes.
func SetExampleTaskfile(b []byte) { exampleTaskfileBytes = b }

var rootCmd = &cobra.Command{
	Use:           "ok",
	Short:         "Interactive Taskfile manager",
	SilenceUsage:  true,
	SilenceErrors: true,
	RunE:          executeRun,
}

func init() {
	rootCmd.PersistentFlags().StringVarP(&taskfileFlag, "taskfile", "t", "", "path to Taskfile (default: auto-discover)")

	rootCmd.PersistentPreRunE = func(_ *cobra.Command, _ []string) error {
		if path, err := taskfile.Discover(taskfileFlag); err == nil {
			taskfilePath = path
		}
		return nil // each subcommand decides how to handle a missing Taskfile
	}

	rootCmd.AddCommand(runCmd, listCmd, genExampleCmd)
}

// Execute is the entry point called from main.
func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}
