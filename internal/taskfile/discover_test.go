package taskfile

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestDiscoverExplicitInvalidPathReturnsActionableError(t *testing.T) {
	_, err := DiscoverWithOptions(DiscoverOptions{Override: "missing.yml"})
	if err == nil {
		t.Fatal("expected error")
	}
	if !strings.Contains(err.Error(), "missing.yml") {
		t.Fatalf("error = %q, want explicit path", err)
	}
}

func TestDiscoverErrorMentionsTaskfileFlag(t *testing.T) {
	root := t.TempDir()
	if err := os.Mkdir(filepath.Join(root, ".git"), 0755); err != nil {
		t.Fatal(err)
	}
	t.Chdir(root)

	_, err := Discover("")
	if !errors.Is(err, ErrNoTaskfile) {
		t.Fatalf("err = %v, want ErrNoTaskfile", err)
	}
	if !strings.Contains(err.Error(), "-t/--taskfile") {
		t.Fatalf("error = %q, want -t/--taskfile hint", err)
	}
}

func TestDiscoverWithDirFindsTaskfileFromDirectory(t *testing.T) {
	root := t.TempDir()
	child := filepath.Join(root, "child")
	if err := os.Mkdir(child, 0755); err != nil {
		t.Fatal(err)
	}
	want := filepath.Join(root, "Taskfile.yml")
	if err := os.WriteFile(want, []byte("version: '3'\n"), 0644); err != nil {
		t.Fatal(err)
	}

	got, err := DiscoverWithOptions(DiscoverOptions{Dir: child})
	if err != nil {
		t.Fatal(err)
	}
	if got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestDiscoverGlobalUsesHomeTaskfile(t *testing.T) {
	home := t.TempDir()
	want := filepath.Join(home, "Taskfile.yaml")
	if err := os.WriteFile(want, []byte("version: '3'\n"), 0644); err != nil {
		t.Fatal(err)
	}
	t.Setenv("HOME", home)

	got, err := DiscoverWithOptions(DiscoverOptions{Global: true})
	if err != nil {
		t.Fatal(err)
	}
	if got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestDiscoverRejectsGlobalWithTaskfile(t *testing.T) {
	_, err := DiscoverWithOptions(DiscoverOptions{Global: true, Override: "Taskfile.yml"})
	if err == nil {
		t.Fatal("expected error")
	}
	if !strings.Contains(err.Error(), "--global") || !strings.Contains(err.Error(), "--taskfile") {
		t.Fatalf("error = %q, want global/taskfile conflict", err)
	}
}
