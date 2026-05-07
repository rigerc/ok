package cmd

import "testing"

func TestCommandNamesFromArgs(t *testing.T) {
	names, err := commandNamesFromArgs([]string{"gemini", "aider"})
	if err != nil {
		t.Fatal(err)
	}
	assertStringSlice(t, names, []string{"gemini", "aider"})
}

func TestCommandNamesFromArgsRejectsDuplicates(t *testing.T) {
	_, err := commandNamesFromArgs([]string{"gemini", "gemini"})
	if err == nil {
		t.Fatal("expected duplicate error")
	}
}
