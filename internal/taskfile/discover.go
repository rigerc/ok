package taskfile

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

// ErrNoTaskfile is returned when no Taskfile can be found within the repo root.
var ErrNoTaskfile = errors.New("no Taskfile found; use -f to specify one")

// Discover finds a Taskfile starting from cwd, stopping at the git root boundary.
// If override is non-empty it is returned directly after validation.
func Discover(override string) (string, error) {
	if override != "" {
		abs, err := filepath.Abs(override)
		if err != nil {
			return "", err
		}
		if _, err := os.Stat(abs); err != nil {
			return "", fmt.Errorf("Taskfile %q: %w", override, err)
		}
		return abs, nil
	}

	dir, err := os.Getwd()
	if err != nil {
		return "", err
	}

	for {
		for _, name := range []string{"Taskfile.yml", "Taskfile.yaml", "taskfile.yml", "taskfile.yaml"} {
			candidate := filepath.Join(dir, name)
			if _, err := os.Stat(candidate); err == nil {
				return candidate, nil
			}
		}

		// Stop at git root — don't escape the repo boundary.
		if _, err := os.Stat(filepath.Join(dir, ".git")); err == nil {
			break
		}

		parent := filepath.Dir(dir)
		if parent == dir {
			break // filesystem root
		}
		dir = parent
	}

	return "", ErrNoTaskfile
}
