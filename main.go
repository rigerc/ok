package main

import (
	_ "embed"

	"github.com/rigerc/ok/cmd"
)

//go:embed Taskfile.yml
var exampleTaskfile []byte

func main() {
	cmd.SetExampleTaskfile(exampleTaskfile)
	cmd.Execute()
}
