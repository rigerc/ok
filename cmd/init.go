package cmd

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"

	huh "charm.land/huh/v2"
	"charm.land/lipgloss/v2"
	"github.com/rigerc/ok/internal/taskfile"
	"github.com/spf13/cobra"
)

var initForce bool

var initCmd = &cobra.Command{
	Use:   "init",
	Short: "Create a basic ok Taskfile",
	Args:  cobra.NoArgs,
	RunE:  executeInit,
}

func executeInit(cmd *cobra.Command, _ []string) error {
	path, err := initTaskfilePath()
	if err != nil {
		return err
	}

	overwrite := initForce
	if !overwrite {
		exists, err := pathExists(path)
		if err != nil {
			return err
		}
		if exists {
			ok, err := confirmOverwrite(path)
			if err != nil {
				return err
			}
			if !ok {
				fmt.Fprintf(cmd.OutOrStdout(), "Skipped %s\n", path)
				return nil
			}
			overwrite = true
		}
	}

	if err := taskfile.InitBasic(path, overwrite); err != nil {
		return err
	}
	fmt.Fprintf(cmd.OutOrStdout(), "Created %s\n", path)
	return nil
}

func ensureTaskfileForAdd() error {
	path, err := taskfile.DiscoverWithOptions(taskfile.DiscoverOptions{
		Override: taskfileFlag,
		Dir:      taskfileDirFlag,
		Global:   globalTaskfileFlag,
	})
	if err == nil {
		taskfilePath = path
		return nil
	}
	if !shouldInitForMissingTaskfile(err) {
		return err
	}

	path, err = initTaskfilePath()
	if err != nil {
		return err
	}
	if err := taskfile.InitBasic(path, false); err != nil {
		return err
	}
	taskfilePath = path
	return nil
}

func shouldInitForMissingTaskfile(err error) bool {
	if errors.Is(err, taskfile.ErrNoTaskfile) {
		return true
	}
	return taskfileFlag != "" && errors.Is(err, os.ErrNotExist)
}

func initTaskfilePath() (string, error) {
	if globalTaskfileFlag {
		if taskfileFlag != "" {
			return "", errors.New("--global cannot be used with --taskfile")
		}
		if taskfileDirFlag != "" {
			return "", errors.New("--global cannot be used with --dir")
		}
		home, err := os.UserHomeDir()
		if err != nil {
			return "", fmt.Errorf("find home directory for global Taskfile: %w", err)
		}
		return filepath.Join(home, "Taskfile.yml"), nil
	}

	startDir, err := initStartDir()
	if err != nil {
		return "", err
	}
	if taskfileFlag != "" {
		path := taskfileFlag
		if !filepath.IsAbs(path) {
			path = filepath.Join(startDir, path)
		}
		return filepath.Abs(path)
	}
	return filepath.Join(startDir, "Taskfile.yml"), nil
}

func initStartDir() (string, error) {
	if taskfileDirFlag == "" {
		return os.Getwd()
	}
	abs, err := filepath.Abs(taskfileDirFlag)
	if err != nil {
		return "", err
	}
	info, err := os.Stat(abs)
	if err != nil {
		return "", fmt.Errorf("directory %q: %w", taskfileDirFlag, err)
	}
	if !info.IsDir() {
		return "", fmt.Errorf("directory %q: not a directory", taskfileDirFlag)
	}
	return abs, nil
}

func pathExists(path string) (bool, error) {
	_, err := os.Stat(path)
	if err == nil {
		return true, nil
	}
	if os.IsNotExist(err) {
		return false, nil
	}
	return false, fmt.Errorf("stat Taskfile %q: %w", path, err)
}

func confirmOverwrite(path string) (bool, error) {
	confirmed := false
	form := huh.NewForm(
		huh.NewGroup(
			huh.NewConfirm().
				Title("Overwrite existing Taskfile?").
				Description(path).
				WithButtonAlignment(lipgloss.Left).
				Value(&confirmed),
		),
	).WithTheme(huh.ThemeFunc(OkTheme))
	if err := form.Run(); err != nil {
		if errors.Is(err, huh.ErrUserAborted) {
			return false, nil
		}
		return false, err
	}
	return confirmed, nil
}

func init() {
	initCmd.Flags().BoolVarP(&initForce, "force", "f", false, "overwrite an existing Taskfile without prompting")
	rootCmd.AddCommand(initCmd)
}
