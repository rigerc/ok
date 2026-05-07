# Task dashboard mode design

A future `ok dashboard` mode should build on the richer task metadata now exposed by `internal/taskfile.Task`.

## Goals

- Show tasks grouped by namespace/root task.
- Surface aliases, summaries, deps, sources/generates, status checks, platforms, and source locations.
- Make common run modifiers discoverable without forcing every run through a long wizard.
- Keep Task as the execution source of truth.

## Proposed layout

```text
┌ Tasks ───────────────┐ ┌ Details ─────────────────────────────┐
│ build                │ │ desc: Build the application           │
│ test (t)             │ │ summary: Runs all Go packages         │
│ api:serve            │ │ deps: build                           │
│ web:dev              │ │ sources: **/*.go                      │
└──────────────────────┘ │ generates: coverage.out               │
                         │ source: Taskfile.yml:12               │
                         └───────────────────────────────────────┘
┌ Run options ───────────────────────────────────────────────────┐
│ [ ] dry  [ ] force  [ ] watch  [ ] parallel  output: default   │
└────────────────────────────────────────────────────────────────┘
```

## Dependencies

- Rich metadata from `ok list --json` and YAML fallback.
- Include-aware enrichment if details from included Taskfiles become necessary.
- Execution abstraction so dashboard actions can be tested without replacing the process.

## First tracer bullet

Add a read-only dashboard that lists tasks and details. After that works, add run-option toggles and execution.
