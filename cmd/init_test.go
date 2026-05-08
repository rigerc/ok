package cmd

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestInitTaskfilePathDefaultsToCWD(t *testing.T) {
	withCommandGlobals(t, func() {
		dir := t.TempDir()
		t.Chdir(dir)
		got, err := initTaskfilePath()
		if err != nil {
			t.Fatal(err)
		}
		want := filepath.Join(dir, "Taskfile.yml")
		if got != want {
			t.Fatalf("path = %q, want %q", got, want)
		}
	})
}

func TestEnsureTaskfileForAddCreatesMissingDefaultTaskfile(t *testing.T) {
	withCommandGlobals(t, func() {
		dir := t.TempDir()
		t.Chdir(dir)
		if err := ensureTaskfileForAdd(); err != nil {
			t.Fatalf("ensureTaskfileForAdd: %v", err)
		}
		wantPath := filepath.Join(dir, "Taskfile.yml")
		if taskfilePath != wantPath {
			t.Fatalf("taskfilePath = %q, want %q", taskfilePath, wantPath)
		}
		data, err := os.ReadFile(wantPath)
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(string(data), "_run:") {
			t.Fatalf("created Taskfile missing skeleton:\n%s", data)
		}
	})
}

func withCommandGlobals(t *testing.T, fn func()) {
	t.Helper()
	oldTaskfileFlag := taskfileFlag
	oldTaskfileDirFlag := taskfileDirFlag
	oldGlobalTaskfileFlag := globalTaskfileFlag
	oldTaskfilePath := taskfilePath
	oldInitForce := initForce
	t.Cleanup(func() {
		taskfileFlag = oldTaskfileFlag
		taskfileDirFlag = oldTaskfileDirFlag
		globalTaskfileFlag = oldGlobalTaskfileFlag
		taskfilePath = oldTaskfilePath
		initForce = oldInitForce
	})
	taskfileFlag = ""
	taskfileDirFlag = ""
	globalTaskfileFlag = false
	taskfilePath = ""
	initForce = false
	fn()
}
