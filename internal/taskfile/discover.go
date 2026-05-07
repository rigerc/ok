package taskfile

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

// ErrNoTaskfile is returned when no Taskfile can be found within the repo root.
var ErrNoTaskfile = errors.New("no Taskfile found; use -t/--taskfile to specify one")

var taskfileNames = []string{"Taskfile.yml", "Taskfile.yaml", "taskfile.yml", "taskfile.yaml"}

// DiscoverOptions controls Taskfile discovery.
type DiscoverOptions struct {
	// Override is an explicit Taskfile path from -t/--taskfile.
	Override string
	// Dir is the directory where Task should look for Taskfiles.
	Dir string
	// Global selects the global Taskfile from $HOME/Taskfile.{yml,yaml}.
	Global bool
}

// Discover finds a Taskfile starting from cwd, stopping at the git root boundary.
// If override is non-empty it is returned directly after validation.
func Discover(override string) (string, error) {
	return DiscoverWithOptions(DiscoverOptions{Override: override})
}

// DiscoverWithOptions finds the Taskfile using Task-like location controls.
func DiscoverWithOptions(opts DiscoverOptions) (string, error) {
	if opts.Global {
		return discoverGlobal(opts)
	}

	startDir, err := resolveStartDir(opts.Dir)
	if err != nil {
		return "", err
	}

	if opts.Override != "" {
		return validateOverride(opts.Override, startDir)
	}

	return discoverFromDir(startDir)
}

func discoverGlobal(opts DiscoverOptions) (string, error) {
	if opts.Override != "" {
		return "", errors.New("--global cannot be used with --taskfile")
	}
	if opts.Dir != "" {
		return "", errors.New("--global cannot be used with --dir")
	}

	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("find home directory for global Taskfile: %w", err)
	}
	for _, name := range []string{"Taskfile.yml", "Taskfile.yaml"} {
		candidate := filepath.Join(home, name)
		if _, err := os.Stat(candidate); err == nil {
			return candidate, nil
		}
	}
	return "", fmt.Errorf("global Taskfile not found in %s; use -t/--taskfile to specify one", home)
}

func resolveStartDir(dir string) (string, error) {
	if dir == "" {
		return os.Getwd()
	}

	abs, err := filepath.Abs(dir)
	if err != nil {
		return "", err
	}
	info, err := os.Stat(abs)
	if err != nil {
		return "", fmt.Errorf("directory %q: %w", dir, err)
	}
	if !info.IsDir() {
		return "", fmt.Errorf("directory %q: not a directory", dir)
	}
	return abs, nil
}

func validateOverride(override, startDir string) (string, error) {
	path := override
	if !filepath.IsAbs(path) {
		path = filepath.Join(startDir, path)
	}
	abs, err := filepath.Abs(path)
	if err != nil {
		return "", err
	}
	if _, err := os.Stat(abs); err != nil {
		return "", fmt.Errorf("Taskfile %q: %w", override, err)
	}
	return abs, nil
}

func discoverFromDir(dir string) (string, error) {
	for {
		for _, name := range taskfileNames {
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
