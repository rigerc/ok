package taskfile_test

import (
	"os"
	"strings"
	"testing"

	"github.com/rigerc/ok/internal/taskfile"
)

func TestAddCommandsAddsWrapperAndHooks(t *testing.T) {
	path := writeTaskfile(t, `version: '3'
tasks:
  _run:
    internal: true
    cmds: [':']
`)

	err := taskfile.AddCommands(path, []taskfile.CommandSpec{{Name: "gemini"}})
	if err != nil {
		t.Fatalf("AddCommands: %v", err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	text := string(data)
	for _, want := range []string{
		"gemini:",
		"desc: Run gemini with global and gemini-specific hooks",
		"APP: gemini",
		"COMMAND: 'gemini {{.CLI_ARGS}}'",
		"_gemini:pre:",
		"_gemini:post:",
		"internal: true",
	} {
		if !strings.Contains(text, want) {
			t.Fatalf("Taskfile missing %q:\n%s", want, text)
		}
	}
}

func TestAddCommandsRejectsExistingTask(t *testing.T) {
	path := writeTaskfile(t, `version: '3'
tasks:
  gemini:
    desc: Existing
`)

	err := taskfile.AddCommands(path, []taskfile.CommandSpec{{Name: "gemini"}})
	if err == nil {
		t.Fatal("expected duplicate task error")
	}
	if !strings.Contains(err.Error(), "already exists") {
		t.Fatalf("err = %v", err)
	}
}

func TestRemoveCommandsRemovesWrapperAndHooks(t *testing.T) {
	path := writeTaskfile(t, `version: '3'
tasks:
  gemini:
    desc: Run Gemini
  _gemini:pre:
    internal: true
    cmds: [':']
  _gemini:post:
    internal: true
    cmds: [':']
  keep:
    desc: Keep me
`)

	err := taskfile.RemoveCommands(path, []string{"gemini"})
	if err != nil {
		t.Fatalf("RemoveCommands: %v", err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	text := string(data)
	for _, removed := range []string{"gemini:", "_gemini:pre:", "_gemini:post:"} {
		if strings.Contains(text, removed) {
			t.Fatalf("Taskfile still contains %q:\n%s", removed, text)
		}
	}
	if !strings.Contains(text, "keep:") {
		t.Fatalf("Taskfile removed unrelated task:\n%s", text)
	}
}

func TestRemoveCommandsRejectsMissingTask(t *testing.T) {
	path := writeTaskfile(t, `version: '3'
tasks:
  keep:
    desc: Keep me
`)

	err := taskfile.RemoveCommands(path, []string{"missing"})
	if err == nil {
		t.Fatal("expected missing task error")
	}
	if !strings.Contains(err.Error(), "not found") {
		t.Fatalf("err = %v", err)
	}
}

func TestAddCommandsPreservesExplicitCommandAndDesc(t *testing.T) {
	path := writeTaskfile(t, `version: '3'
tasks: {}
`)

	err := taskfile.AddCommands(path, []taskfile.CommandSpec{{
		Name:    "serve",
		Command: "go run ./cmd/server --port 8080 {{.CLI_ARGS}}",
		Desc:    "Run the server",
	}})
	if err != nil {
		t.Fatalf("AddCommands: %v", err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	text := string(data)
	if !strings.Contains(text, "desc: Run the server") {
		t.Fatalf("explicit desc not found:\n%s", text)
	}
	if !strings.Contains(text, "COMMAND: 'go run ./cmd/server --port 8080 {{.CLI_ARGS}}'") {
		t.Fatalf("explicit command not found:\n%s", text)
	}
}
