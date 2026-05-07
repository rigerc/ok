package cmd

import (
	"strings"
	"testing"

	"github.com/rigerc/ok/internal/taskfile"
	"github.com/spf13/cobra"
)

func TestFormatHooksNoteIgnoresEmptyHooks(t *testing.T) {
	hooks := &taskfile.TaskHooks{AppName: "demo"}
	if got := formatHooksNote(hooks, false); got != "" {
		t.Fatalf("summary = %q, want empty", got)
	}
	if got := formatHooksNote(hooks, true); got != "" {
		t.Fatalf("details = %q, want empty", got)
	}
}

func TestHasDisplayableHooksHandlesNil(t *testing.T) {
	if hasDisplayableHooks(nil) {
		t.Fatal("nil hooks should not be displayable")
	}
}

func TestFormatTaskOptionIncludesAliases(t *testing.T) {
	got := formatTaskOption(taskfile.Task{Name: "build", Aliases: []string{"b", "compile"}})
	if got != "build (b, compile)" {
		t.Fatalf("got %q", got)
	}
}

func TestFormatTaskDetailsIncludesRichMetadata(t *testing.T) {
	got := formatTaskDetails(taskfile.Task{
		Name:         "test",
		Desc:         "Run tests",
		Summary:      "Runs all packages",
		Aliases:      []string{"t"},
		Deps:         []string{"build"},
		Sources:      []string{"**/*.go"},
		Generates:    []string{"coverage.out"},
		Platforms:    []string{"linux"},
		Prompt:       "Run now?",
		Dir:          "backend",
		HookWarnings: []string{"app pre hook missing"},
	})
	for _, want := range []string{"Run tests", "Runs all packages", "aliases: t", "deps: build", "sources: **/*.go", "generates: coverage.out", "platforms: linux", "prompt: Run now?", "dir: backend", "hook warnings: app pre hook missing"} {
		if !strings.Contains(got, want) {
			t.Fatalf("details = %q, want %q", got, want)
		}
	}
}

func TestMatchesCompletionUsesTaskNamesAndAliases(t *testing.T) {
	task := taskfile.Task{Name: "build", Aliases: []string{"compile"}}
	if !matchesCompletion(task, "b") {
		t.Fatal("expected name match")
	}
	if !matchesCompletion(task, "comp") {
		t.Fatal("expected alias match")
	}
	if matchesCompletion(task, "test") {
		t.Fatal("unexpected match")
	}
}

func TestTaskLocationArgsUsesDirAndTaskfile(t *testing.T) {
	resetRunFlagState(t)

	taskfileDirFlag = "backend"
	taskfilePath = "/repo/backend/Taskfile.yml"

	got := taskLocationArgs()
	want := []string{"--dir", "backend", "-t", "/repo/backend/Taskfile.yml"}
	assertStringSlice(t, got, want)
}

func TestTaskLocationArgsUsesGlobal(t *testing.T) {
	resetRunFlagState(t)

	globalTaskfileFlag = true

	got := taskLocationArgs()
	want := []string{"--global"}
	assertStringSlice(t, got, want)
}

func TestSplitRunArgsInteractiveWithPassthrough(t *testing.T) {
	cmd := &cobra.Command{}
	cmd.SetArgs([]string{"--", "--flag", "value"})
	cmd.SetIn(strings.NewReader(""))
	_ = cmd.ParseFlags([]string{"--", "--flag", "value"})

	taskName, cliArgs := splitRunArgs(cmd, []string{"--flag", "value"})
	if taskName != "" {
		t.Fatalf("taskName = %q, want empty", taskName)
	}
	assertStringSlice(t, cliArgs, []string{"--flag", "value"})
}

func TestSplitRunArgsDirectTaskWithPassthrough(t *testing.T) {
	cmd := &cobra.Command{}
	cmd.SetArgs([]string{"build", "--", "--flag", "value"})
	_ = cmd.ParseFlags([]string{"build", "--", "--flag", "value"})

	taskName, cliArgs := splitRunArgs(cmd, []string{"build", "--flag", "value"})
	if taskName != "build" {
		t.Fatalf("taskName = %q, want build", taskName)
	}
	assertStringSlice(t, cliArgs, []string{"--flag", "value"})
}

func TestFindTask(t *testing.T) {
	task, ok := findTask([]taskfile.Task{{Name: "build"}}, "build")
	if !ok {
		t.Fatal("expected task")
	}
	if task.Name != "build" {
		t.Fatalf("task.Name = %q, want build", task.Name)
	}
}

func TestRequiredStringRejectsBlankValues(t *testing.T) {
	validate := requiredString("ENV")
	if err := validate("value"); err != nil {
		t.Fatalf("validate non-empty: %v", err)
	}
	if err := validate("  "); err == nil {
		t.Fatal("expected blank value error")
	}
}

func TestTaskRunArgsForwardsSelectedFlags(t *testing.T) {
	resetRunFlagState(t)

	runDry = true
	runForce = true
	runWatch = true
	runInterval = "500ms"
	runParallel = true
	runConcurrency = 4
	runFailfast = true
	runOutput = "group"
	runColor = "true"
	runYes = true
	runInteractive = true
	runVerbose = true
	runSilent = true
	runStatus = true
	runSummary = true

	got := taskRunArgs()
	want := []string{
		"--dry",
		"--force",
		"--watch",
		"--interval", "500ms",
		"--parallel",
		"--concurrency", "4",
		"--failfast",
		"--output", "group",
		"--color", "true",
		"--yes",
		"--interactive",
		"--verbose",
		"--silent",
		"--status",
		"--summary",
	}
	assertStringSlice(t, got, want)
}

func resetRunFlagState(t *testing.T) {
	t.Helper()

	oldTaskfileDirFlag := taskfileDirFlag
	oldGlobalTaskfileFlag := globalTaskfileFlag
	oldTaskfilePath := taskfilePath
	oldRunDry := runDry
	oldRunForce := runForce
	oldRunWatch := runWatch
	oldRunInterval := runInterval
	oldRunParallel := runParallel
	oldRunConcurrency := runConcurrency
	oldRunFailfast := runFailfast
	oldRunOutput := runOutput
	oldRunColor := runColor
	oldRunYes := runYes
	oldRunInteractive := runInteractive
	oldRunVerbose := runVerbose
	oldRunSilent := runSilent
	oldRunStatus := runStatus
	oldRunSummary := runSummary

	taskfileDirFlag = ""
	globalTaskfileFlag = false
	taskfilePath = ""
	runDry = false
	runForce = false
	runWatch = false
	runInterval = ""
	runParallel = false
	runConcurrency = 0
	runFailfast = false
	runOutput = ""
	runColor = ""
	runYes = false
	runInteractive = false
	runVerbose = false
	runSilent = false
	runStatus = false
	runSummary = false

	t.Cleanup(func() {
		taskfileDirFlag = oldTaskfileDirFlag
		globalTaskfileFlag = oldGlobalTaskfileFlag
		taskfilePath = oldTaskfilePath
		runDry = oldRunDry
		runForce = oldRunForce
		runWatch = oldRunWatch
		runInterval = oldRunInterval
		runParallel = oldRunParallel
		runConcurrency = oldRunConcurrency
		runFailfast = oldRunFailfast
		runOutput = oldRunOutput
		runColor = oldRunColor
		runYes = oldRunYes
		runInteractive = oldRunInteractive
		runVerbose = oldRunVerbose
		runSilent = oldRunSilent
		runStatus = oldRunStatus
		runSummary = oldRunSummary
	})
}

func assertStringSlice(t *testing.T, got, want []string) {
	t.Helper()

	if len(got) != len(want) {
		t.Fatalf("got %#v, want %#v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("got %#v, want %#v", got, want)
		}
	}
}

func TestRunNoteHeightExpandsForHookDetails(t *testing.T) {
	hooks := &taskfile.TaskHooks{
		AppName: "demo",
		AppPre:  []string{"echo pre"},
		AppPost: []string{"echo post"},
	}

	summary := formatHooksNote(hooks, false)
	details := formatHooksNote(hooks, true)
	if strings.Contains(summary, "[tab]") {
		t.Fatalf("summary = %q, want no inline tab hint", summary)
	}
	if strings.Contains(details, "[tab]") {
		t.Fatalf("details = %q, want no inline tab hint", details)
	}
	if !strings.Contains(details, "echo pre") || !strings.Contains(details, "echo post") {
		t.Fatalf("details = %q, want hook commands", details)
	}
	if runNoteHeight(details) <= runNoteHeight(summary) {
		t.Fatalf("details height = %d, want greater than summary height %d", runNoteHeight(details), runNoteHeight(summary))
	}
}
