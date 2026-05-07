# Task CLI parity notes

`ok` is a frontend for [Task](https://taskfile.dev). It intentionally delegates task execution to the `task` binary and forwards Task-owned behavior whenever possible.

## Location precedence

`ok` resolves the Taskfile before listing or running tasks:

1. `--global` uses `$HOME/Taskfile.yml` or `$HOME/Taskfile.yaml`.
2. `--taskfile/-t` uses the explicit file path. When `--dir` is also set, relative taskfile paths are resolved from that directory.
3. `--dir/-d` changes the directory where `ok` starts Taskfile discovery.
4. With no location flags, `ok` searches upward from the current working directory until the repository root.

`--global` cannot be combined with `--taskfile` or `--dir` because Task defines it as the Taskfile in `$HOME`.

## Config and environment precedence

Task's documented precedence is:

```text
config files < environment variables < CLI flags
```

`ok` preserves that model by forwarding Task flags to the `task` process instead of evaluating Task configuration itself. Environment variables such as `TASK_COLOR`, `TASK_CONCURRENCY`, `TASK_FAILFAST`, `TASK_VERBOSE`, `TASK_SILENT`, and `NO_COLOR` are inherited by the child process.

When an `ok` flag maps to a Task flag, the explicit `ok` flag is forwarded on the final `task` command line and therefore has normal Task CLI precedence over config files and environment variables.

## Forwarded run flags

`ok` currently forwards these run modifiers:

- `--dry`
- `--force`
- `--watch`
- `--interval`
- `--parallel`
- `--concurrency`
- `--failfast`
- `--output`
- `--color`
- `--yes`
- `--interactive`
- `--verbose`
- `--silent`
- `--status`
- `--summary`

`ok list` forwards:

- `--list-all`
- `--sort`
- `--json`

## Delegated settings

`ok` does not currently parse `.taskrc.yml`; Task still reads that file when executing. If `ok` later needs to display an "effective config" view, it should use the same precedence documented above and avoid overriding Task's own evaluation rules.
