# Taskfile parsing strategy

`ok` uses a layered parsing strategy:

1. Prefer `task --list/--list-all --json` because Task owns include resolution, namespaces, sorting, and visibility semantics.
2. Enrich the returned task list from the root Taskfile YAML for metadata that `ok` needs in its UI, such as required vars and hook conventions.
3. Fall back to direct YAML parsing when the `task` binary is unavailable.

## Current YAML fallback coverage

The fallback supports common Taskfile v3 task shapes:

- scalar shorthand tasks
- list shorthand tasks
- object tasks
- `cmd` and `cmds`
- `desc` and `summary`
- `aliases`
- `deps`
- `sources`
- `generates`
- `status`
- `preconditions`
- `platforms`
- `prompt`
- `dir`
- `label`
- `watch`
- `internal` filtering, with `--list-all` support
- `requires.vars`, including non-string enum values converted for display

## Known limits

`ok` does not yet fully resolve Taskfile include graphs during YAML enrichment. When the Task binary is available, included and namespaced tasks are listed correctly by `task --json`, but root-YAML enrichment may not attach vars/hooks from included Taskfiles.

## Task Go package API spike decision

Task exposes Go packages such as `github.com/go-task/task/v3`, `taskfile.Reader`, and `taskfile/ast`. The Task docs label these APIs as experimental and subject to breaking changes. For now, `ok` avoids taking that dependency and keeps using the Task binary as the source of truth for listing semantics.

Revisit this decision if include-aware enrichment becomes more important than dependency/API stability.
