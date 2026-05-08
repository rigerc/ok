# ok

[![Go Reference](https://pkg.go.dev/badge/github.com/rigerc/ok.svg)](https://pkg.go.dev/github.com/rigerc/ok)
[![Go Version](https://img.shields.io/badge/go-1.26+-00ADD8?logo=go&logoColor=white)](https://go.dev/)
[![Taskfile](https://img.shields.io/badge/powered%20by-Task-29B6F6)](https://taskfile.dev/)

`ok` is an interactive frontend for [Task](https://taskfile.dev/). It discovers your `Taskfile.yml`, lets you pick a task from a terminal UI, shows useful task metadata and hook previews, prompts for required variables, then delegates execution to the real `task` binary.

It is designed for projects that use Task as their automation layer but want a friendlier command picker and a lightweight convention for pre/post lifecycle hooks.

## Features

- Interactive task picker powered by Charm's `huh` and Bubble Tea stack.
- Direct task execution: `ok build` or `ok run build`.
- Argument passthrough after `--` for Task's `CLI_ARGS` / `CLI_ARGS_LIST`.
- Required variable prompts from `requires.vars`, including enum choices.
- Rich task metadata in `ok list --json`.
- Taskfile discovery with `--taskfile`, `--dir`, and `--global`.
- Common Task flag forwarding: `--dry`, `--force`, `--watch`, `--parallel`, `--concurrency`, `--failfast`, `--output`, `--color`, `--yes`, `--interactive`, `--verbose`, `--silent`, `--status`, and `--summary`.
- Optional hook convention previews for `_global:pre`, `_global:post`, `_<app>:pre`, and `_<app>:post`.
- Add new wrapper commands with `ok add cmd1 cmd2` or an interactive wizard.
- Edit wrapper commands with `ok edit cmd` or an interactive picker.
- Remove wrapper commands with `ok rem cmd1 cmd2` or an interactive picker.
- Shell completions for Bash, Zsh, Fish, and PowerShell.
- `gen-example` command for writing the bundled example Taskfile.

## Table of contents

- [Install](#install)
- [Quick start](#quick-start)
- [Usage](#usage)
- [Taskfile discovery](#taskfile-discovery)
- [Hook convention](#hook-convention)
- [Development](#development)
- [Documentation](#documentation)
- [Roadmap](#roadmap)
- [License](#license)

## Install

### Prerequisites

- Go 1.26+
- [Task](https://taskfile.dev/installation/) installed and available as `task`

### From source

```bash
git clone https://github.com/rigerc/ok.git
cd ok
go build ./...
go install .
```

Or, once published as a module release:

```bash
go install github.com/rigerc/ok@latest
```

## Quick start

Create or enter a project with a Taskfile:

```yaml
version: '3'

tasks:
  build:
    desc: Build the project
    cmds:
      - go build ./...

  test:
    desc: Run tests
    requires:
      vars:
        - name: ENV
          enum: [dev, ci]
    cmds:
      - echo "testing in {{.ENV}}"
      - go test ./...
```

Open the picker:

```bash
ok
```

Run a task directly:

```bash
ok build
```

Forward arguments to Task's `{{.CLI_ARGS}}`:

```bash
ok run deploy -- --region eu-west-1 --verbose
```

List tasks:

```bash
ok list
ok list --json
ok list --list-all --sort none
```

## Usage

```bash
ok [task] [-- args...]
ok run [task] [-- args...]
ok list [--json] [--list-all] [--sort default|alphanumeric|none]
ok add [cmd...]
ok edit [cmd]
ok rem [cmd...]
ok gen-example
ok completion [bash|zsh|fish|powershell]
```

### Examples

```bash
# Pick a task interactively
ok

# Run a task by name
ok test

# Use a specific Taskfile
ok --taskfile ./build/Taskfile.yml list

# Run from another directory
ok --dir ./backend run test

# Use your global Taskfile
ok --global list

# Forward Task execution flags
ok run build --dry
ok run test --force --verbose
ok run dev --watch --interval 500ms

# Pass arguments through to CLI_ARGS
ok run release -- --tag v1.2.3

# Add wrapper tasks and matching placeholder hooks
ok add gemini aider

# Start the add wizard
ok add

# Edit a wrapper task's name, shell command, or description
ok edit gemini

# Pick a wrapper task to edit
ok edit

# Remove wrapper tasks and matching placeholder hooks
ok rem gemini aider

# Start the remove picker
ok rem
```

### Shell completion

```bash
# Bash
ok completion bash > /etc/bash_completion.d/ok

# Zsh
ok completion zsh > "${fpath[1]}/_ok"

# Fish
ok completion fish > ~/.config/fish/completions/ok.fish

# PowerShell
ok completion powershell > ok.ps1
```

Task-name completion is dynamic when `ok` can discover and read the current Taskfile.

## Taskfile discovery

`ok` resolves the Taskfile before listing or running tasks:

1. `--global` uses `$HOME/Taskfile.yml` or `$HOME/Taskfile.yaml`.
2. `--taskfile/-t` uses an explicit Taskfile path.
3. `--dir/-d` changes the directory where discovery starts.
4. With no location flags, `ok` searches upward from the current directory until the repository root.

`ok` delegates Task-owned behavior to the `task` binary. Task config and environment precedence remains:

```text
config files < environment variables < CLI flags
```

See [Task CLI parity notes](docs/task-cli-parity.md) for details.

## Hook convention

`ok` can preview lifecycle hooks when your Taskfile follows this optional convention:

```yaml
tasks:
  api:
    desc: Run API with hooks
    cmds:
      - task: _run
        vars:
          APP: api
          COMMAND: go run ./cmd/api {{.CLI_ARGS}}

  _global:pre:
    internal: true
    cmds:
      - echo before every app

  _api:pre:
    internal: true
    cmds:
      - echo before api

  _api:post:
    internal: true
    cmds:
      - echo after api
```

In the picker, press <kbd>Tab</kbd> to expand hook details when hooks are available.

`ok edit [cmd]` edits wrapper tasks that call `_run` with `vars.APP` and `vars.COMMAND`; when you rename a wrapper, matching `_<cmd>:pre` and `_<cmd>:post` placeholder hooks are renamed too.

Full convention: [docs/hook-convention.md](docs/hook-convention.md).

## Development

Run tests:

```bash
go test ./...
```

Build locally:

```bash
go build -o ok .
```

Generate the bundled example Taskfile into the current directory:

```bash
ok gen-example
```

Useful project docs:

- [Task CLI parity notes](docs/task-cli-parity.md)
- [Taskfile parsing strategy](docs/taskfile-parsing.md)
- [Hook convention](docs/hook-convention.md)
- [Internal architecture notes](docs/internal-architecture.md)
- [Task dashboard mode design](docs/task-dashboard-mode.md)

## Roadmap

Tracked in `td` tasks in this repository. Current areas of focus include:

- Include-aware Taskfile enrichment.
- Interactive run option toggles before execution.
- A richer task dashboard mode.
- Further command-state refactoring for easier tests.

## License

No license file is currently included. Add a `LICENSE` file before distributing this project as open source.
