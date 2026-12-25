package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/aquasecurity/table"
)

type Todo struct {
	Title       string
	Completed   bool
	Daily       bool
	CreatedAt   time.Time
	CompletedAt *time.Time
}

type Todos []Todo

func isSameDay(a, b time.Time) bool {
	ay, am, ad := a.Local().Date()
	by, bm, bd := b.Local().Date()
	return ay == by && am == bm && ad == bd
}

func sanitizeTitle(title string) string {
	r := strings.NewReplacer("\r\n", " ", "\n", " ", "\r", " ")
	return strings.TrimSpace(r.Replace(title))
}

func (todos *Todos) validateIndex(index int) error {
	if len(*todos) == 0 {
		return fmt.Errorf("invalid index %d: todo list is empty", index)
	}
	if index < 0 || index >= len(*todos) {
		return fmt.Errorf("invalid index %d: must be between 0 and %d", index, len(*todos)-1)
	}
	return nil
}

// add appends a new todo with a non-empty trimmed title.
func (todos *Todos) add(title string) error {
	cleanTitle := strings.TrimSpace(title)
	if cleanTitle == "" {
		return fmt.Errorf("todo title cannot be empty")
	}

	todo := Todo{
		Title:       cleanTitle,
		Completed:   false,
		Daily:       false,
		CompletedAt: nil,
		CreatedAt:   time.Now(),
	}

	*todos = append(*todos, todo)
	return nil
}

// delete removes the todo at index.
func (todos *Todos) delete(index int) error {
	if err := todos.validateIndex(index); err != nil {
		return err
	}

	t := *todos
	*todos = append(t[:index], t[index+1:]...)
	return nil
}

// toggle flips the Completed field of the todo at index.
// Clearing completion also resets CompletedAt to nil.
func (todos *Todos) toggle(index int) error {
	if err := todos.validateIndex(index); err != nil {
		return err
	}

	t := *todos
	if !t[index].Completed {
		completionTime := time.Now()
		t[index].CompletedAt = &completionTime
		t[index].Completed = true
	} else {
		t[index].CompletedAt = nil
		t[index].Completed = false
	}
	return nil
}

// toggleDaily flips whether the todo at index resets every day.
func (todos *Todos) toggleDaily(index int) error {
	if err := todos.validateIndex(index); err != nil {
		return err
	}

	t := *todos
	t[index].Daily = !t[index].Daily
	return nil
}

// syncDaily resets completed daily todos when a new calendar day has started.
// It returns true if at least one todo was reset.
func (todos *Todos) syncDaily(now time.Time) bool {
	changed := false
	t := *todos
	for i := range t {
		if !t[i].Daily || !t[i].Completed {
			continue
		}
		if t[i].CompletedAt == nil || !isSameDay(*t[i].CompletedAt, now) {
			t[i].Completed = false
			t[i].CompletedAt = nil
			changed = true
		}
	}
	return changed
}

// edit updates the title of the todo at index.
func (todos *Todos) edit(index int, title string) error {
	if err := todos.validateIndex(index); err != nil {
		return err
	}

	cleanTitle := strings.TrimSpace(title)
	if cleanTitle == "" {
		return fmt.Errorf("todo title cannot be empty")
	}

	(*todos)[index].Title = cleanTitle
	return nil
}

// ANSI color helpers
const (
	ansiReset   = "\033[0m"
	ansiBold    = "\033[1m"
	ansiDim     = "\033[2m"
	ansiGreen   = "\033[32m"
	ansiYellow  = "\033[33m"
	ansiCyan    = "\033[36m"
	ansiMagenta = "\033[35m"
)

func colorize(enabled bool, code, text string) string {
	if !enabled || text == "" {
		return text
	}
	return code + text + ansiReset
}

func useColor(noColorFlag bool) bool {
	if noColorFlag {
		return false
	}
	if _, exists := os.LookupEnv("NO_COLOR"); exists {
		return false
	}
	return true
}

// print renders the todo list as an ASCII-safe terminal table.
func (todos *Todos) print(color bool) {
	tbl := table.New(os.Stdout)

	tbl.SetRowLines(false)
	tbl.SetHeaders(
		colorize(color, ansiBold+ansiCyan, "#"),
		colorize(color, ansiBold+ansiCyan, "Title"),
		colorize(color, ansiBold+ansiCyan, "Completed"),
		colorize(color, ansiBold+ansiCyan, "Daily"),
		colorize(color, ansiBold+ansiCyan, "CreatedAt"),
		colorize(color, ansiBold+ansiCyan, "CompletedAt"),
	)

	for index, t := range *todos {
		title := sanitizeTitle(t.Title)
		completed := "[ ]"
		completedAt := ""
		if t.Completed {
			completed = colorize(color, ansiGreen, "[x]")
			title = colorize(color, ansiGreen, title)
			if t.CompletedAt != nil {
				completedAt = colorize(color, ansiDim, t.CompletedAt.Format(time.RFC1123))
			}
		} else {
			completed = colorize(color, ansiYellow, "[ ]")
		}

		daily := colorize(color, ansiDim, "No")
		if t.Daily {
			daily = colorize(color, ansiMagenta, "Yes")
		}

		tbl.AddRow(
			colorize(color, ansiDim, strconv.Itoa(index)),
			title,
			completed,
			daily,
			colorize(color, ansiDim, t.CreatedAt.Format(time.RFC1123)),
			completedAt,
		)
	}

	tbl.Render()
}
