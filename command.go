package main

import (
	"flag"
	"fmt"
	"strconv"
	"strings"
)

type Cmdflags struct {
	Add     string
	Delete  int
	Edit    string
	Toggle  int
	Daily   int
	List    bool
	NoColor bool
	set     map[string]bool
}

func NewCmdFlags() *Cmdflags {
	cf := Cmdflags{
		set: make(map[string]bool),
	}
	flag.StringVar(&cf.Add, "add", "", "Add a new todo; specify title")
	flag.StringVar(&cf.Edit, "edit", "", "Edit an existing todo by its index; format id:new_title")
	flag.IntVar(&cf.Delete, "delete", -1, "Delete an existing todo by its index")
	flag.IntVar(&cf.Toggle, "toggle", -1, "Toggle the existing todo's completed field")
	flag.IntVar(&cf.Daily, "daily", -1, "Toggle whether an existing todo respawns every day")
	flag.BoolVar(&cf.List, "list", false, "List out all todos")
	flag.BoolVar(&cf.NoColor, "no-color", false, "Disable colorized table output")

	flag.Parse()

	flag.Visit(func(f *flag.Flag) {
		cf.set[f.Name] = true
	})

	return &cf
}

// Execute runs the requested command and reports whether todos were modified.
func (cf *Cmdflags) Execute(todos *Todos) (bool, error) {
	cmdCount := 0
	for name := range cf.set {
		if name == "no-color" {
			continue
		}
		cmdCount++
	}

	if cmdCount == 0 {
		return false, fmt.Errorf("no command provided; use -list, -add, -edit, -toggle, -daily, or -delete")
	}
	if cmdCount > 1 {
		return false, fmt.Errorf("multiple command flags provided; please pass only one command at a time")
	}

	switch {
	case cf.set["list"]:
		if !cf.List {
			return false, fmt.Errorf("no command provided; use -list, -add, -edit, -toggle, -daily, or -delete")
		}
		todos.print(useColor(cf.NoColor))
		return false, nil

	case cf.set["add"]:
		if err := todos.add(cf.Add); err != nil {
			return false, err
		}
		return true, nil

	case cf.set["edit"]:
		parts := strings.SplitN(cf.Edit, ":", 2)
		if len(parts) != 2 {
			return false, fmt.Errorf("invalid format for edit; please use id:new_title")
		}

		index, err := strconv.Atoi(strings.TrimSpace(parts[0]))
		if err != nil {
			return false, fmt.Errorf("invalid index for edit: %q", parts[0])
		}

		if err := todos.edit(index, parts[1]); err != nil {
			return false, err
		}
		return true, nil

	case cf.set["toggle"]:
		if err := todos.toggle(cf.Toggle); err != nil {
			return false, err
		}
		return true, nil

	case cf.set["daily"]:
		if err := todos.toggleDaily(cf.Daily); err != nil {
			return false, err
		}
		return true, nil

	case cf.set["delete"]:
		if err := todos.delete(cf.Delete); err != nil {
			return false, err
		}
		return true, nil

	default:
		return false, fmt.Errorf("invalid command")
	}
}
