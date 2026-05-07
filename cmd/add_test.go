package cmd

import "testing"

func TestCommandSpecsFromArgs(t *testing.T) {
	specs, err := commandSpecsFromArgs([]string{"gemini", "aider"})
	if err != nil {
		t.Fatal(err)
	}
	if len(specs) != 2 {
		t.Fatalf("len = %d, want 2", len(specs))
	}
	if specs[0].Name != "gemini" || specs[1].Name != "aider" {
		t.Fatalf("unexpected specs: %#v", specs)
	}
}

func TestCommandSpecsFromArgsRejectsDuplicates(t *testing.T) {
	_, err := commandSpecsFromArgs([]string{"gemini", "gemini"})
	if err == nil {
		t.Fatal("expected duplicate error")
	}
}
