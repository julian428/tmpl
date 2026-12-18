package template

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestCreate(t *testing.T) {
	t.Run("creates new file with content", func(t *testing.T) {
		target := filepath.Join(t.TempDir(), "alu.sv")
		if err := Create(target, []byte("module alu;"), false); err != nil {
			t.Fatalf("Create() unexpected error: %v", err)
		}

		got, err := os.ReadFile(target)
		if err != nil {
			t.Fatalf("ReadFile() unexpected error: %v", err)
		}
		if string(got) != "module alu;" {
			t.Errorf("file content = %q, want %q", string(got), "module alu;")
		}
	})

	t.Run("creates empty file when content is nil", func(t *testing.T) {
		target := filepath.Join(t.TempDir(), "empty.txt")
		if err := Create(target, nil, false); err != nil {
			t.Fatalf("Create() unexpected error: %v", err)
		}

		got, err := os.ReadFile(target)
		if err != nil {
			t.Fatalf("ReadFile() unexpected error: %v", err)
		}
		if len(got) != 0 {
			t.Errorf("expected empty file, got %q", string(got))
		}
	})

	t.Run("refuses to overwrite existing file without force", func(t *testing.T) {
		target := filepath.Join(t.TempDir(), "existing.sv")
		if err := os.WriteFile(target, []byte("original"), 0644); err != nil {
			t.Fatalf("setup WriteFile: %v", err)
		}

		err := Create(target, []byte("overwritten"), false)
		if !errors.Is(err, os.ErrExist) {
			t.Fatalf("Create() error = %v, want os.ErrExist", err)
		}

		got, _ := os.ReadFile(target)
		if string(got) != "original" {
			t.Errorf("existing file was modified: got %q, want %q", string(got), "original")
		}
	})

	t.Run("overwrites existing file with force", func(t *testing.T) {
		target := filepath.Join(t.TempDir(), "existing.sv")
		if err := os.WriteFile(target, []byte("original long content"), 0644); err != nil {
			t.Fatalf("setup WriteFile: %v", err)
		}

		if err := Create(target, []byte("new"), true); err != nil {
			t.Fatalf("Create(force=true) unexpected error: %v", err)
		}

		got, err := os.ReadFile(target)
		if err != nil {
			t.Fatalf("ReadFile() unexpected error: %v", err)
		}
		if string(got) != "new" {
			t.Errorf("file content = %q, want %q", string(got), "new")
		}
	})
}
