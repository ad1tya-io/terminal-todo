# Terminal Todo

A lightweight command-line todo manager written in Go. Tasks are stored in a JSON file and displayed as a formatted terminal table.

## Features

- Add, edit, list, toggle completion, and delete todos by index
- **Daily recurring todos (`-daily`)** that automatically reset to incomplete (`[ ]`) on the next calendar day
- Safe JSON persistence with atomic writes (temp file + rename) and malformed-JSON protection (won't overwrite corrupted files)
- Configurable storage path via the `TODO_FILE` environment variable
- Clear validation and error handling for invalid indices, empty titles, and conflicting/missing flags

## Requirements

- Go `1.26.6` (see [go.mod](go.mod))

## Installation

Build and install the binary into your Go bin folder (`%USERPROFILE%\go\bin` on Windows):

```bash
go install .
```

Or build it locally:

```bash
go build -o todo.exe .
```

### Share one todo list across directories

By default, `todo` reads and writes `todos.json` in your current working directory. Set `TODO_FILE` to use a single file from anywhere:

**PowerShell:**
```powershell
setx TODO_FILE "B:\Projects\terminal-todo\todos.json"
```

**macOS / Linux:**
```bash
export TODO_FILE="$HOME/.todos.json"
```

Open a new terminal after setting `setx` for the change to take effect.

## Usage

Run one command flag per invocation:

| Flag | Example | Description |
| --- | --- | --- |
| `-list` | `todo -list` | Display all todos in a table |
| `-add` | `todo -add "Buy milk"` | Add a new todo with a non-empty title |
| `-edit` | `todo -edit "0:Buy oat milk"` | Update a todo's title using `index:new_title` |
| `-toggle` | `todo -toggle 0` | Mark a todo complete/incomplete (clears `CompletedAt` when un-toggled) |
| `-daily` | `todo -daily 0` | Toggle whether a todo resets every calendar day |
| `-delete` | `todo -delete 0` | Remove the todo at the given index |
| `-h` | `todo -h` | Show flag help |

You can also run it directly without building:

```bash
go run . -list
```

### Daily Recurring Todos

Mark any task as daily with `-daily <index>`:

```bash
todo -add "Daily standup"
todo -daily 0
todo -toggle 0   # marked [x] for today
```

When you run `todo` on a later calendar day, completed daily tasks automatically reset to `[ ]` with `CompletedAt` cleared.

## Project Structure

- [main.go](main.go) — Entry point, `TODO_FILE` resolution, loading, daily sync, command execution, and conditional saving
- [command.go](command.go) — CLI flag parsing and dispatch (enforces exactly one command per run)
- [todo.go](todo.go) — `Todo` / `Todos` data model, validation, daily sync logic, and table rendering
- [storage.go](storage.go) — Generic JSON `Storage[T]` with atomic writes and safe error handling
- [todo_test.go](todo_test.go) — Unit tests for validation, toggling, daily sync, CLI edge cases, and storage

## Testing

```bash
go test -v ./...
```
