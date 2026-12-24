package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

type Storage[T any] struct {
	FileName string
}

func NewStorage[T any](fileName string) *Storage[T] {
	return &Storage[T]{FileName: fileName}
}

// Save writes data as formatted JSON atomically using a temporary file and rename.
func (s *Storage[T]) Save(data T) error {
	fileData, err := json.MarshalIndent(data, "", "    ")
	if err != nil {
		return fmt.Errorf("marshal %s: %w", s.FileName, err)
	}

	dir := filepath.Dir(s.FileName)
	tmpFile, err := os.CreateTemp(dir, ".todo-*.tmp")
	if err != nil {
		return fmt.Errorf("create temp file for %s: %w", s.FileName, err)
	}
	tmpName := tmpFile.Name()

	cleanup := func() {
		_ = os.Remove(tmpName)
	}

	if _, err := tmpFile.Write(fileData); err != nil {
		_ = tmpFile.Close()
		cleanup()
		return fmt.Errorf("write temp file for %s: %w", s.FileName, err)
	}
	if err := tmpFile.Chmod(0644); err != nil {
		_ = tmpFile.Close()
		cleanup()
		return fmt.Errorf("chmod temp file for %s: %w", s.FileName, err)
	}
	if err := tmpFile.Close(); err != nil {
		cleanup()
		return fmt.Errorf("close temp file for %s: %w", s.FileName, err)
	}
	if err := os.Rename(tmpName, s.FileName); err != nil {
		cleanup()
		return fmt.Errorf("replace %s: %w", s.FileName, err)
	}

	return nil
}

// Load reads JSON from FileName into data. If the file does not exist yet, it returns nil.
func (s *Storage[T]) Load(data *T) error {
	fileData, err := os.ReadFile(s.FileName)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil
		}
		return fmt.Errorf("read %s: %w", s.FileName, err)
	}

	if err := json.Unmarshal(fileData, data); err != nil {
		return fmt.Errorf("parse %s: %w", s.FileName, err)
	}

	return nil
}
