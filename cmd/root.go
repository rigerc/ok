package cmd

import (
	"fmt"
	"os"

	"github.com/rigerc/ok/internal/taskfile"
	"github.com/spf13/cobra"
)

var (
	taskfileFlag         string // raw -t flag value
	taskfileDirFlag      string // raw -d flag value
	globalTaskfileFlag   bool
	taskfilePath         string // resolved Taskfile path
	exampleTaskfileBytes []byte
)

// SetExampleTaskfile is called from main to hand off the embedded Taskfile bytes.
func SetExampleTaskfile(b []byte) { exampleTaskfileBytes = b }

var rootCmd = &cobra.Command{
	Use:           "ok [task] [-- args...]",
	Short:         "Interactive Taskfile manager",
	Args:          cobra.ArbitraryArgs,
	SilenceUsage:  true,
	SilenceErrors: true,
	RunE:          executeRun,
}

func init() {
	rootCmd.PersistentFlags().StringVarP(&taskfileFlag, "taskfile", "t", "", "path to Taskfile (default: auto-discover)")
	rootCmd.PersistentFlags().StringVarP(&taskfileDirFlag, "dir", "d", "", "directory where Task should look for Taskfiles")
	rootCmd.PersistentFlags().BoolVarP(&globalTaskfileFlag, "global", "g", false, "use $HOME/Taskfile.{yml,yaml}")
	addRunFlags(rootCmd)

	rootCmd.PersistentPreRunE = func(cmd *cobra.Command, _ []string) error {
		if cmd == genExampleCmd || cmd == completionCmd || cmd == initCmd || cmd == addCmd {
			return nil
		}

		path, err := taskfile.DiscoverWithOptions(taskfile.DiscoverOptions{
			Override: taskfileFlag,
			Dir:      taskfileDirFlag,
			Global:   globalTaskfileFlag,
		})
		if err != nil {
			return err
		}
		taskfilePath = path
		return nil
	}

	addRunFlags(runCmd)
	rootCmd.AddCommand(runCmd, listCmd, genExampleCmd)
}

// Execute is the entry point called from main.
func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}
