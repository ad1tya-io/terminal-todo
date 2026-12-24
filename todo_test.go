package main

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestAddAndEditValidation(t *testing.T) {
	todos := Todos{}

	if err := todos.add(""); err == nil {
		t.Fatal("expected error for empty title")
	}
	if err := todos.add("   "); err == nil {
		t.Fatal("expected error for whitespace-only title")
	}
	if err := todos.add("  Buy milk  "); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if todos[0].Title != "Buy milk" {
		t.Fatalf("expected trimmed title %q, got %q", "Buy milk", todos[0].Title)
	}

	if err := todos.edit(0, "   "); err == nil {
		t.Fatal("expected error for empty edit title")
	}
	if err := todos.edit(5, "Valid"); err == nil {
		t.Fatal("expected error for out-of-bounds edit")
	}
}

func TestToggleClearsCompletedAt(t *testing.T) {
	todos := Todos{}
	_ = todos.add("Task")

	if err := todos.toggle(0); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !todos[0].Completed || todos[0].CompletedAt == nil {
		t.Fatal("expected task to be completed with CompletedAt set")
	}

	if err := todos.toggle(0); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if todos[0].Completed || todos[0].CompletedAt != nil {
		t.Fatal("expected un-toggled task to have Completed=false and CompletedAt=nil")
	}
}

func TestDailyToggleAndSync(t *testing.T) {
	day1 := time.Date(2026, 12, 24, 9, 0, 0, 0, time.Local)
	day1Later := time.Date(2026, 12, 24, 21, 0, 0, 0, time.Local)
	day2 := time.Date(2026, 12, 25, 0, 5, 0, 0, time.Local)

	todos := Todos{
		{Title: "Daily Stretch", Completed: true, Daily: true, CreatedAt: day1, CompletedAt: &day1},
		{Title: "One-off Task", Completed: true, Daily: false, CreatedAt: day1, CompletedAt: &day1},
		{Title: "Corrupt Daily", Completed: true, Daily: true, CreatedAt: day1, CompletedAt: nil},
	}

	// Same day: only the completed daily task with nil CompletedAt resets.
	if changed := todos.syncDaily(day1Later); !changed {
		t.Fatal("expected syncDaily to reset completed daily task with nil CompletedAt")
	}
	if !todos[0].Completed {
		t.Fatal("expected daily task completed today to stay completed on the same day")
	}
	if todos[2].Completed {
		t.Fatal("expected corrupt daily task to be reset")
	}

	// Next day: daily task resets, one-off task stays completed.
	if changed := todos.syncDaily(day2); !changed {
		t.Fatal("expected syncDaily to report change on a new day")
	}
	if todos[0].Completed || todos[0].CompletedAt != nil {
		t.Fatal("expected daily task to reset to incomplete on a new day")
	}
	if !todos[1].Completed {
		t.Fatal("expected non-daily task to remain completed")
	}

	// Toggle daily off/on.
	if err := todos.toggleDaily(0); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if todos[0].Daily {
		t.Fatal("expected Daily to be toggled off")
	}
	if err := todos.toggleDaily(0); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !todos[0].Daily {
		t.Fatal("expected Daily to be toggled back on")
	}
}

func TestExecuteEdgeCases(t *testing.T) {
	todos := Todos{}
	_ = todos.add("Existing")

	cases := []struct {
		name string
		cf   Cmdflags
	}{
		{"no flags", Cmdflags{set: map[string]bool{}}},
		{"multiple flags", Cmdflags{Add: "X", List: true, set: map[string]bool{"add": true, "list": true}}},
		{"delete -1", Cmdflags{Delete: -1, set: map[string]bool{"delete": true}}},
		{"toggle -1", Cmdflags{Toggle: -1, set: map[string]bool{"toggle": true}}},
		{"daily -1", Cmdflags{Daily: -1, set: map[string]bool{"daily": true}}},
		{"empty add", Cmdflags{Add: "", set: map[string]bool{"add": true}}},
		{"empty edit title", Cmdflags{Edit: "0:", set: map[string]bool{"edit": true}}},
		{"bad edit index", Cmdflags{Edit: "abc:Title", set: map[string]bool{"edit": true}}},
		{"bad edit format", Cmdflags{Edit: "0", set: map[string]bool{"edit": true}}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			changed, err := tc.cf.Execute(&todos)
			if err == nil {
				t.Fatalf("expected error for case %q, got nil", tc.name)
			}
			if changed {
				t.Fatalf("expected changed=false on error for case %q", tc.name)
			}
		})
	}
}

func TestStorageLoadAndSave(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "todos.json")
	storage := NewStorage[Todos](path)

	// Missing file should not error.
	var loaded Todos
	if err := storage.Load(&loaded); err != nil {
		t.Fatalf("expected nil error for missing file, got: %v", err)
	}

	// Save and reload round-trip.
	_ = loaded.add("Persist me")
	_ = loaded.toggleDaily(0)
	if err := storage.Save(loaded); err != nil {
		t.Fatalf("unexpected save error: %v", err)
	}

	var reloaded Todos
	if err := storage.Load(&reloaded); err != nil {
		t.Fatalf("unexpected load error: %v", err)
	}
	if len(reloaded) != 1 || reloaded[0].Title != "Persist me" || !reloaded[0].Daily {
		t.Fatalf("unexpected reloaded data: %+v", reloaded)
	}

	// Malformed JSON should return an error.
	if err := os.WriteFile(path, []byte("{bad json"), 0644); err != nil {
		t.Fatalf("write bad json: %v", err)
	}
	var bad Todos
	if err := storage.Load(&bad); err == nil {
		t.Fatal("expected error when loading malformed JSON")
	}
}
