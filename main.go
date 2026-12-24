package main

import (
	"fmt"
	"os"
	"time"
)

func main() {
	fileName := os.Getenv("TODO_FILE")
	if fileName == "" {
		fileName = "todos.json"
	}

	todos := Todos{}
	storage := NewStorage[Todos](fileName)
	if err := storage.Load(&todos); err != nil {
		fmt.Fprintf(os.Stderr, "Error loading todos: %v\n", err)
		os.Exit(1)
	}

	dailyChanged := todos.syncDaily(time.Now())

	cmdflags := NewCmdFlags()
	changed, err := cmdflags.Execute(&todos)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}

	if changed || dailyChanged {
		if err := storage.Save(todos); err != nil {
			fmt.Fprintf(os.Stderr, "Error saving todos: %v\n", err)
			os.Exit(1)
		}
	}
}
