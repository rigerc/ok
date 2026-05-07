package cmd

import (
	"strings"
	"testing"

	"github.com/rigerc/ok/internal/taskfile"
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

func TestRunNoteHeightExpandsForHookDetails(t *testing.T) {
	hooks := &taskfile.TaskHooks{
		AppName: "demo",
		AppPre:  []string{"echo pre"},
		AppPost: []string{"echo post"},
	}

	summary := formatHooksNote(hooks, false)
	details := formatHooksNote(hooks, true)
	if !strings.Contains(summary, "[tab] expand") {
		t.Fatalf("summary = %q, want expand hint", summary)
	}
	if !strings.Contains(details, "[tab] collapse") {
		t.Fatalf("details = %q, want collapse hint", details)
	}
	if runNoteHeight(details) <= runNoteHeight(summary) {
		t.Fatalf("details height = %d, want greater than summary height %d", runNoteHeight(details), runNoteHeight(summary))
	}
}
