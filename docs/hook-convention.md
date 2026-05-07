# ok Taskfile hook convention

`ok` can display hook commands around wrapper-style application tasks. This convention is optional; normal Taskfiles still work without it.

## Global hooks

Global hooks apply to every public task when the hook tasks exist:

```yaml
tasks:
  _global:pre:
    internal: true
    cmds:
      - echo before every app

  _global:post:
    internal: true
    cmds:
      - echo after every app
```

## App-specific hooks

A public task opts into app-specific hooks by invoking `_run` with a literal `APP` var:

```yaml
tasks:
  api:
    desc: Run API
    cmds:
      - task: _run
        vars:
          APP: api
          COMMAND: go run ./cmd/api

  _api:pre:
    internal: true
    cmds:
      - echo before api

  _api:post:
    internal: true
    cmds:
      - echo after api
```

`ok` looks for:

- `_global:pre`
- `_global:post`
- `_<APP>:pre`
- `_<APP>:post`

Only direct shell commands and `{cmd: ...}` entries are displayed. Task references, deferred calls, and no-op `:` commands are skipped in the hook preview.

## Validation warnings

`ok list --json` exposes `hook_warnings` when the convention looks malformed. Current warnings include:

- a task invokes `_run` but `vars.APP` is not a literal string
- `_<APP>:pre` is missing
- `_<APP>:post` is missing

Dynamic templated APP values may still work when Task runs, but `ok` cannot statically connect them to app-specific hook task names.
