package taskfile_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/rigerc/ok/internal/taskfile"
)

func TestInitBasicCreatesTaskfileSkeleton(t *testing.T) {
	path := filepath.Join(t.TempDir(), "Taskfile.yml")
	if err := taskfile.InitBasic(path, false); err != nil {
		t.Fatalf("InitBasic: %v", err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	text := string(data)
	for _, want := range []string{
		"version: '3'",
		"_run:",
		"vars: [APP, COMMAND]",
		"task: _global:pre",
		"task: _app:pre",
		"task: _app:post",
		"task: _global:post",
		"'{{.COMMAND}}'",
		"_global:pre:",
		"_global:post:",
	} {
		if !strings.Contains(text, want) {
			t.Fatalf("Taskfile missing %q:\n%s", want, text)
		}
	}
}

func TestInitBasicRejectsExistingWithoutOverwrite(t *testing.T) {
	path := filepath.Join(t.TempDir(), "Taskfile.yml")
	if err := os.WriteFile(path, []byte("existing"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := taskfile.InitBasic(path, false); err == nil {
		t.Fatal("expected existing Taskfile error")
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != "existing" {
		t.Fatalf("existing file was overwritten: %q", data)
	}
}

func TestInitBasicOverwritesWhenRequested(t *testing.T) {
	path := filepath.Join(t.TempDir(), "Taskfile.yml")
	if err := os.WriteFile(path, []byte("existing"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := taskfile.InitBasic(path, true); err != nil {
		t.Fatalf("InitBasic overwrite: %v", err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), "_run:") {
		t.Fatalf("Taskfile was not overwritten with skeleton:\n%s", data)
	}
}
