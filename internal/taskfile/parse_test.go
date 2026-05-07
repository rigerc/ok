package taskfile_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/rigerc/ok/internal/taskfile"
)

func writeTaskfile(t *testing.T, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "Taskfile.yml")
	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestListTasks_Basic(t *testing.T) {
	path := writeTaskfile(t, `version: '3'
tasks:
  build:
    desc: Build the project
    cmds:
      - go build ./...
  test:
    desc: Run tests
    deps: [build]
    cmds:
      - go test ./...
`)
	tasks, err := taskfile.ListTasks(path)
	if err != nil {
		t.Fatalf("ListTasks: %v", err)
	}
	if len(tasks) != 2 {
		t.Fatalf("expected 2 tasks, got %d: %v", len(tasks), tasks)
	}

	byName := make(map[string]taskfile.Task)
	for _, tk := range tasks {
		byName[tk.Name] = tk
	}

	if byName["build"].Desc != "Build the project" {
		t.Errorf("build desc = %q", byName["build"].Desc)
	}
	if byName["test"].Desc != "Run tests" {
		t.Errorf("test desc = %q", byName["test"].Desc)
	}
}

func TestListTasks_FiltersInternal(t *testing.T) {
	path := writeTaskfile(t, `version: '3'
tasks:
  public:
    desc: Visible
  _hidden:
    internal: true
    desc: Hidden
`)
	tasks, err := taskfile.ListTasks(path)
	if err != nil {
		t.Fatalf("ListTasks: %v", err)
	}
	for _, tk := range tasks {
		if tk.Name == "_hidden" {
			t.Error("internal task should be filtered out")
		}
	}
	if len(tasks) != 1 {
		t.Fatalf("expected 1 task, got %d", len(tasks))
	}
}

func TestListTasks_SortedByName(t *testing.T) {
	path := writeTaskfile(t, `version: '3'
tasks:
  zebra:
    desc: Last
  apple:
    desc: First
  mango:
    desc: Middle
`)
	tasks, err := taskfile.ListTasks(path)
	if err != nil {
		t.Fatalf("ListTasks: %v", err)
	}
	names := make([]string, len(tasks))
	for i, tk := range tasks {
		names[i] = tk.Name
	}
	want := []string{"apple", "mango", "zebra"}
	for i, n := range want {
		if names[i] != n {
			t.Errorf("tasks[%d] = %q, want %q", i, names[i], n)
		}
	}
}

func TestListTasks_YAMLFallbackRichMetadataAndShorthand(t *testing.T) {
	t.Setenv("PATH", "")
	path := writeTaskfile(t, `version: '3'
tasks:
  build: go build ./...
  test:
    aliases: [t]
    desc: Run tests
    summary: Runs the full Go test suite
    deps:
      - build
      - task: lint
    cmd: go test ./...
    sources: ['**/*.go']
    generates: [coverage.out]
    status:
      - test -f coverage.out
    preconditions:
      - sh: test -f go.mod
    platforms: [linux, darwin]
    prompt: Run tests now?
    dir: ./backend
    label: backend tests
    watch: true
`)
	tasks, err := taskfile.ListTasks(path)
	if err != nil {
		t.Fatalf("ListTasks: %v", err)
	}

	byName := make(map[string]taskfile.Task)
	for _, tk := range tasks {
		byName[tk.Name] = tk
	}

	if _, ok := byName["build"]; !ok {
		t.Fatal("shorthand scalar task not listed")
	}
	testTask := byName["test"]
	if testTask.Summary != "Runs the full Go test suite" {
		t.Fatalf("summary = %q", testTask.Summary)
	}
	assertStrings(t, testTask.Aliases, []string{"t"})
	assertStrings(t, testTask.Deps, []string{"build", "lint"})
	assertStrings(t, testTask.Sources, []string{"**/*.go"})
	assertStrings(t, testTask.Generates, []string{"coverage.out"})
	assertStrings(t, testTask.Status, []string{"test -f coverage.out"})
	assertStrings(t, testTask.Platforms, []string{"linux", "darwin"})
	if testTask.Prompt != "Run tests now?" || testTask.Dir != "./backend" || testTask.Label != "backend tests" || !testTask.Watch {
		t.Fatalf("unexpected rich metadata: %#v", testTask)
	}
}

func TestListTasks_ListAllIncludesInternalInYAMLFallback(t *testing.T) {
	t.Setenv("PATH", "")
	path := writeTaskfile(t, `version: '3'
tasks:
  public:
    desc: Visible
  _hidden:
    internal: true
    desc: Hidden
`)
	tasks, err := taskfile.ListTasksWithOptions(path, taskfile.ListOptions{All: true})
	if err != nil {
		t.Fatalf("ListTasksWithOptions: %v", err)
	}
	if len(tasks) != 2 {
		t.Fatalf("expected 2 tasks, got %d", len(tasks))
	}
}

func TestListTasks_RequiresVarsEnrich(t *testing.T) {
	path := writeTaskfile(t, `version: '3'
tasks:
  deploy:
    desc: Deploy the app
    requires:
      vars:
        - name: ENV
          enum:
            - dev
            - staging
            - prod
            - 1
        - REGION
`)
	tasks, err := taskfile.ListTasks(path)
	if err != nil {
		t.Fatalf("ListTasks: %v", err)
	}
	if len(tasks) != 1 {
		t.Fatalf("expected 1 task, got %d", len(tasks))
	}

	deploy := tasks[0]
	if len(deploy.Vars) != 2 {
		t.Fatalf("expected 2 vars, got %d: %v", len(deploy.Vars), deploy.Vars)
	}

	byName := make(map[string]taskfile.TaskVar)
	for _, v := range deploy.Vars {
		byName[v.Name] = v
	}

	if len(byName["ENV"].Enum) != 4 {
		t.Errorf("ENV enum = %v, want [dev staging prod 1]", byName["ENV"].Enum)
	}
	if len(byName["REGION"].Enum) != 0 {
		t.Errorf("REGION should have no enum, got %v", byName["REGION"].Enum)
	}
}

func TestListTasks_HooksEnrich(t *testing.T) {
	path := writeTaskfile(t, `version: '3'
tasks:
  app:
    desc: Run app with hooks
    cmds:
      - task: _run
        vars: {APP: demo, COMMAND: 'demo {{.CLI_ARGS}}'}
  plain:
    desc: Run without app hooks
    cmds:
      - echo plain
  _run:
    internal: true
    cmds:
      - task: _global:pre
      - task: _app:pre
      - defer:
          task: _app:post
      - defer:
          task: _global:post
      - '{{.COMMAND}}'
  _global:pre:
    internal: true
    cmds:
      - echo global pre
      - cmd: echo global pre map
      - task: ignored-task-ref
  _global:post:
    internal: true
    cmds:
      - echo global post
  _app:pre:
    internal: true
    cmds:
      - task: _{{.APP}}:pre
  _app:post:
    internal: true
    cmds:
      - task: _{{.APP}}:post
  _demo:pre:
    internal: true
    cmds:
      - echo app pre
  _demo:post:
    internal: true
    cmds:
      - cmd: echo app post
      - defer: echo ignored defer
`)
	tasks, err := taskfile.ListTasks(path)
	if err != nil {
		t.Fatalf("ListTasks: %v", err)
	}

	byName := make(map[string]taskfile.Task)
	for _, tk := range tasks {
		byName[tk.Name] = tk
	}

	app := byName["app"]
	if app.Hooks == nil {
		t.Fatal("app hooks are nil")
	}
	if app.Hooks.AppName != "demo" {
		t.Fatalf("AppName = %q, want demo", app.Hooks.AppName)
	}
	assertStrings(t, app.Hooks.GlobalPre, []string{"echo global pre", "echo global pre map"})
	assertStrings(t, app.Hooks.GlobalPost, []string{"echo global post"})
	assertStrings(t, app.Hooks.AppPre, []string{"echo app pre"})
	assertStrings(t, app.Hooks.AppPost, []string{"echo app post"})

	plain := byName["plain"]
	if plain.Hooks == nil {
		t.Fatal("plain should still show global hooks")
	}
	if plain.Hooks.AppName != "" {
		t.Fatalf("plain AppName = %q, want empty", plain.Hooks.AppName)
	}
	assertStrings(t, plain.Hooks.GlobalPre, []string{"echo global pre", "echo global pre map"})
	assertStrings(t, plain.Hooks.GlobalPost, []string{"echo global post"})
	assertStrings(t, plain.Hooks.AppPre, nil)
	assertStrings(t, plain.Hooks.AppPost, nil)
}

func TestListTasks_HookWarnings(t *testing.T) {
	path := writeTaskfile(t, `version: '3'
tasks:
  dynamic:
    desc: Dynamic app hook
    cmds:
      - task: _run
        vars: {APP: '{{.APP}}'}
  missing:
    desc: Missing app hooks
    cmds:
      - task: _run
        vars: {APP: api}
  _run:
    internal: true
    cmds: [':']
`)
	tasks, err := taskfile.ListTasks(path)
	if err != nil {
		t.Fatalf("ListTasks: %v", err)
	}
	byName := make(map[string]taskfile.Task)
	for _, tk := range tasks {
		byName[tk.Name] = tk
	}
	if len(byName["dynamic"].HookWarnings) == 0 {
		t.Fatal("expected dynamic APP warning")
	}
	assertStrings(t, byName["missing"].HookWarnings, []string{"app pre hook _api:pre not found", "app post hook _api:post not found"})
}

func TestListTasks_HooksIgnoreNoopCommands(t *testing.T) {
	path := writeTaskfile(t, `version: '3'
tasks:
  app:
    desc: Run app with placeholder hooks
    cmds:
      - task: _run
        vars: {APP: demo, COMMAND: demo}
  _run:
    internal: true
    cmds:
      - task: _global:pre
      - task: _app:pre
      - defer:
          task: _app:post
      - defer:
          task: _global:post
      - '{{.COMMAND}}'
  _global:pre:
    internal: true
    cmds:
      - ':'
      - cmd: ':'
  _global:post:
    internal: true
    cmds:
      - ':'
  _app:pre:
    internal: true
    cmds:
      - task: _{{.APP}}:pre
  _app:post:
    internal: true
    cmds:
      - task: _{{.APP}}:post
  _demo:pre:
    internal: true
    cmds:
      - ':'
  _demo:post:
    internal: true
    cmds:
      - cmd: ':'
`)
	tasks, err := taskfile.ListTasks(path)
	if err != nil {
		t.Fatalf("ListTasks: %v", err)
	}
	if len(tasks) != 1 {
		t.Fatalf("expected 1 task, got %d", len(tasks))
	}

	hooks := tasks[0].Hooks
	if hooks == nil {
		t.Fatal("hooks are nil")
	}
	assertStrings(t, hooks.GlobalPre, nil)
	assertStrings(t, hooks.GlobalPost, nil)
	assertStrings(t, hooks.AppPre, nil)
	assertStrings(t, hooks.AppPost, nil)
}

func assertStrings(t *testing.T, got, want []string) {
	t.Helper()
	if len(got) != len(want) {
		t.Fatalf("got %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("got %v, want %v", got, want)
		}
	}
}
