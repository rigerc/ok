package taskfile_test

import (
	"os"
	"strings"
	"testing"

	"github.com/rigerc/ok/internal/taskfile"
)

func TestReadCommandSpecExtractsWrapper(t *testing.T) {
	path := writeTaskfile(t, `version: '3'
tasks:
  gemini:
    desc: Run Gemini
    cmds:
      - task: _run
        vars:
          APP: gemini
          COMMAND: 'gemini --model pro {{.CLI_ARGS}}'
`)

	spec, err := taskfile.ReadCommandSpec(path, "gemini")
	if err != nil {
		t.Fatalf("ReadCommandSpec: %v", err)
	}
	if spec.Name != "gemini" || spec.Desc != "Run Gemini" || spec.Command != "gemini --model pro {{.CLI_ARGS}}" {
		t.Fatalf("unexpected spec: %#v", spec)
	}
}

func TestUpdateCommandUpdatesDescAndCommand(t *testing.T) {
	path := writeTaskfile(t, wrapperTaskfile("gemini"))

	err := taskfile.UpdateCommand(path, "gemini", taskfile.CommandSpec{
		Name:    "gemini",
		Desc:    "Run Gemini Pro",
		Command: "gemini --model pro",
	})
	if err != nil {
		t.Fatalf("UpdateCommand: %v", err)
	}
	text := readFileString(t, path)
	for _, want := range []string{
		"gemini:",
		"desc: Run Gemini Pro",
		"APP: gemini",
		"COMMAND: 'gemini --model pro {{.CLI_ARGS}}'",
	} {
		if !strings.Contains(text, want) {
			t.Fatalf("Taskfile missing %q:\n%s", want, text)
		}
	}
}

func TestUpdateCommandRenamesWrapperAndHooks(t *testing.T) {
	path := writeTaskfile(t, wrapperTaskfile("gemini"))

	err := taskfile.UpdateCommand(path, "gemini", taskfile.CommandSpec{
		Name:    "aider",
		Desc:    "Run Aider",
		Command: "aider {{.CLI_ARGS}}",
	})
	if err != nil {
		t.Fatalf("UpdateCommand: %v", err)
	}
	text := readFileString(t, path)
	for _, want := range []string{"aider:", "_aider:pre:", "_aider:post:", "APP: aider", "COMMAND: 'aider {{.CLI_ARGS}}'"} {
		if !strings.Contains(text, want) {
			t.Fatalf("Taskfile missing %q:\n%s", want, text)
		}
	}
	for _, removed := range []string{"gemini:", "_gemini:pre:", "_gemini:post:"} {
		if strings.Contains(text, removed) {
			t.Fatalf("Taskfile still contains %q:\n%s", removed, text)
		}
	}
}

func TestUpdateCommandRejectsMissingTask(t *testing.T) {
	path := writeTaskfile(t, `version: '3'
tasks: {}
`)

	err := taskfile.UpdateCommand(path, "missing", taskfile.CommandSpec{Name: "missing"})
	if err == nil || !strings.Contains(err.Error(), "not found") {
		t.Fatalf("err = %v, want not found", err)
	}
}

func TestUpdateCommandRejectsNonWrapperTask(t *testing.T) {
	path := writeTaskfile(t, `version: '3'
tasks:
  build:
    desc: Build
    cmds:
      - go build ./...
`)

	err := taskfile.UpdateCommand(path, "build", taskfile.CommandSpec{Name: "build", Command: "go test"})
	if err == nil || !strings.Contains(err.Error(), "not an ok wrapper task") {
		t.Fatalf("err = %v, want non-wrapper", err)
	}
}

func TestUpdateCommandRejectsRenameCollision(t *testing.T) {
	path := writeTaskfile(t, `version: '3'
tasks:
  gemini:
    desc: Run Gemini
    cmds:
      - task: _run
        vars:
          APP: gemini
          COMMAND: 'gemini {{.CLI_ARGS}}'
  aider:
    desc: Existing
`)

	err := taskfile.UpdateCommand(path, "gemini", taskfile.CommandSpec{Name: "aider"})
	if err == nil || !strings.Contains(err.Error(), "already exists") {
		t.Fatalf("err = %v, want collision", err)
	}
}

func TestListCommandSpecsOnlyReturnsWrappers(t *testing.T) {
	path := writeTaskfile(t, `version: '3'
tasks:
  gemini:
    desc: Run Gemini
    cmds:
      - task: _run
        vars:
          APP: gemini
          COMMAND: 'gemini {{.CLI_ARGS}}'
  build:
    desc: Build
    cmds:
      - go build ./...
  _internal:
    internal: true
    cmds:
      - task: _run
        vars:
          APP: internal
          COMMAND: 'internal {{.CLI_ARGS}}'
`)

	specs, err := taskfile.ListCommandSpecs(path)
	if err != nil {
		t.Fatalf("ListCommandSpecs: %v", err)
	}
	if len(specs) != 1 || specs[0].Name != "gemini" {
		t.Fatalf("unexpected specs: %#v", specs)
	}
}

func wrapperTaskfile(name string) string {
	return `version: '3'
tasks:
  ` + name + `:
    desc: Run ` + name + `
    cmds:
      - task: _run
        vars:
          APP: ` + name + `
          COMMAND: '` + name + ` {{.CLI_ARGS}}'
  _` + name + `:pre:
    internal: true
    cmds: [':']
  _` + name + `:post:
    internal: true
    cmds: [':']
`
}

func readFileString(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}
