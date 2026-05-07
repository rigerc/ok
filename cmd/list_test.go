package cmd

import (
	"bytes"
	"testing"

	"github.com/rigerc/ok/internal/taskfile"
)

func TestRenderTaskListAlignsDescriptions(t *testing.T) {
	var buf bytes.Buffer
	tasks := []taskfile.Task{
		{Name: "build", Desc: "Build app"},
		{Name: "test-all", Desc: "Run tests"},
		{Name: "clean"},
	}
	if err := renderTaskList(&buf, tasks); err != nil {
		t.Fatal(err)
	}

	want := "build     Build app\ntest-all  Run tests\nclean\n"
	if got := buf.String(); got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}
