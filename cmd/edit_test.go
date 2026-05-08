package cmd

import (
	"strings"
	"testing"

	"github.com/rigerc/ok/internal/taskfile"
)

func TestCommandNameFromEditArgs(t *testing.T) {
	name, err := commandNameFromEditArgs([]string{"gemini"})
	if err != nil {
		t.Fatal(err)
	}
	if name != "gemini" {
		t.Fatalf("name = %q, want gemini", name)
	}

	name, err = commandNameFromEditArgs(nil)
	if err != nil {
		t.Fatal(err)
	}
	if name != "" {
		t.Fatalf("name = %q, want empty", name)
	}
}

func TestCommandNameFromEditArgsRejectsMany(t *testing.T) {
	_, err := commandNameFromEditArgs([]string{"gemini", "aider"})
	if err == nil {
		t.Fatal("expected too many args error")
	}
}

func TestFormatCommandSpecOption(t *testing.T) {
	got := formatCommandSpecOption(taskfile.CommandSpec{Name: "gemini", Desc: "Run Gemini"})
	if got != "gemini — Run Gemini" {
		t.Fatalf("got %q", got)
	}

	got = formatCommandSpecOption(taskfile.CommandSpec{Name: "aider"})
	if got != "aider" {
		t.Fatalf("got %q", got)
	}
}

func TestCommandSpecOptionsUsesNamesAsValues(t *testing.T) {
	options := commandSpecOptions([]taskfile.CommandSpec{{Name: "gemini", Desc: "Run Gemini"}})
	if len(options) != 1 {
		t.Fatalf("len = %d, want 1", len(options))
	}
	if !strings.Contains(options[0].String(), "gemini") {
		t.Fatalf("option = %q, want gemini label", options[0].String())
	}
}
