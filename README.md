# Terminal Todo
A lightweight command-line todo manager written in Go. Terminal Todo lets you add, list, edit, complete, and delete tasks directly from your terminal. Tasks are stored locally in `todos.json`.
## Features
- Add new todo items
- List todos in a formatted table
- Edit an existing todo
- Mark todos as complete or incomplete
- Delete todos by index
- Automatically save and load tasks from JSON
## Requirements
- Go 1.26 or newer
## Installation
Clone the repository and enter the project directory:
```bash
git clone https://github.com/ad1tya-io/terminal-todo.git
cd terminal-todo
```
Build the executable:
```bash
go build -o todo
```
## Usage
Run commands through `go run .` or the compiled `todo` executable.
### List todos
```bash
go run . -list
```
### Add a todo
```bash
go run . -add "Finish project README"
```
### Edit a todo
Use the todo's index and provide a new title in `index:new_title` format:
```bash
go run . -edit "0:Update project documentation"
```
### Toggle a todo
```bash
go run . -toggle 0
```
This marks an incomplete todo as complete, or a complete todo as incomplete.
### Delete a todo
```bash
go run . -delete 0
```
## Built executable
After building, replace `go run .` with `./todo`:
```bash
./todo -list
./todo -add "Review pull request"
./todo -toggle 0
```
## Data storage
Todos are stored in `todos.json` in the directory where the program is run. The file is loaded at startup and updated after every command.
## License
This project is licensed under the [MIT License](LICENSE).
