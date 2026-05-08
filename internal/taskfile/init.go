package taskfile

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

const basicTaskfile = `version: '3'

tasks:
  _run:
    internal: true
    requires:
      vars: [APP, COMMAND]
    cmds:
      - task: _global:pre
        vars: {APP: '{{.APP}}'}
      - task: _app:pre
        vars: {APP: '{{.APP}}'}
      - defer:
          task: _app:post
          vars: {APP: '{{.APP}}'}
      - defer:
          task: _global:post
          vars: {APP: '{{.APP}}'}
      - '{{.COMMAND}}'

  _app:pre:
    internal: true
    requires:
      vars: [APP]
    cmds:
      - task: _{{.APP}}:pre

  _app:post:
    internal: true
    requires:
      vars: [APP]
    cmds:
      - task: _{{.APP}}:post

  _global:pre:
    internal: true
    requires:
      vars: [APP]
    cmds:
      - ':'

  _global:post:
    internal: true
    requires:
      vars: [APP]
    cmds:
      - ':'
`

// BasicTaskfile returns the default ok Taskfile skeleton.
func BasicTaskfile() []byte {
	return []byte(basicTaskfile)
}

// InitBasic creates a basic ok Taskfile skeleton at path.
func InitBasic(path string, overwrite bool) error {
	if strings.TrimSpace(path) == "" {
		return fmt.Errorf("Taskfile path cannot be blank")
	}
	if _, err := os.Stat(path); err == nil && !overwrite {
		return fmt.Errorf("Taskfile %q already exists", path)
	} else if err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("stat Taskfile %q: %w", path, err)
	}

	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return fmt.Errorf("create Taskfile directory: %w", err)
	}
	if err := os.WriteFile(path, BasicTaskfile(), 0644); err != nil {
		return fmt.Errorf("write Taskfile %q: %w", path, err)
	}
	return nil
}
