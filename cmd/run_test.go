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

func TestRunSelectHeightExpandsForDetails(t *testing.T) {
	hooks := &taskfile.TaskHooks{
		AppName: "demo",
		AppPre:  []string{"echo pre"},
		AppPost: []string{"echo post"},
	}

	summary := runTaskDescription("Run demo", hooks, false)
	details := runTaskDescription("Run demo", hooks, true)
	if !strings.Contains(summary, "[tab] expand") {
		t.Fatalf("summary = %q, want expand hint", summary)
	}
	if !strings.Contains(details, "[tab] collapse") {
		t.Fatalf("details = %q, want collapse hint", details)
	}
	if runSelectHeight(details) <= runSelectHeight(summary) {
		t.Fatalf("details height = %d, want greater than summary height %d", runSelectHeight(details), runSelectHeight(summary))
	}
}
