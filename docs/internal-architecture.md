# Internal architecture notes

## Current state

`cmd` still uses package-level Cobra commands and package-level flag state. This keeps the CLI small, but it makes whole-command tests harder because tests must reset global state between runs.

## Incremental direction

Prefer extracting pure helpers before a full command factory refactor:

- argument planning helpers, such as `taskRunArgs`, `taskLocationArgs`, and `splitRunArgs`
- rendering helpers, such as `renderTaskList`
- parsing helpers in `internal/taskfile`

These helpers are now unit-testable without running an interactive TUI or replacing the current process.

## Future refactor

A future `newRootCmd(app *App) *cobra.Command` factory can move the remaining global state into an `App` struct:

```go
type App struct {
    TaskfileFlag string
    TaskfileDir  string
    Global       bool
    TaskfilePath string
    ExecTask     func(string, []string, []string) error
}
```

That refactor should preserve the public CLI while allowing command-level tests to create fresh command trees independently.
