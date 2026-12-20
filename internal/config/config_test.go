package config

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestRead(t *testing.T) {
	t.Run("parses valid full config", func(t *testing.T) {
		input := `{
			"templates_dir": "/opt/templates",
			"variables": {
				"author": "Julian",
				"license": "MIT"
			}
		}`

		cfg, err := Read(strings.NewReader(input))
		if err != nil {
			t.Fatalf("Read() unexpected error: %v", err)
		}
		if cfg.TemplatesDir != "/opt/templates" {
			t.Errorf("TemplatesDir = %q, want %q", cfg.TemplatesDir, "/opt/templates")
		}
		if cfg.Variables["author"] != "Julian" || cfg.Variables["license"] != "MIT" {
			t.Errorf("Variables = %v, want author=Julian, license=MIT", cfg.Variables)
		}
	})

	t.Run("parses empty json object with non-nil variables map", func(t *testing.T) {
		cfg, err := Read(strings.NewReader(`{}`))
		if err != nil {
			t.Fatalf("Read({}) unexpected error: %v", err)
		}
		if cfg.Variables == nil {
			t.Error("Variables is nil; initializing an empty map prevents panics on maps.Copy")
		}
	})

	t.Run("expands leading tilde in templates_dir", func(t *testing.T) {
		fakeHome := t.TempDir()
		t.Setenv("HOME", fakeHome)

		cfg, err := Read(strings.NewReader(`{"templates_dir": "~/MyTemplates"}`))
		if err != nil {
			t.Fatalf("Read() unexpected error: %v", err)
		}
		want := filepath.Join(fakeHome, "MyTemplates")
		if cfg.TemplatesDir != want {
			t.Errorf("TemplatesDir = %q, want %q", cfg.TemplatesDir, want)
		}
	})

	t.Run("rejects unknown fields", func(t *testing.T) {
		if _, err := Read(strings.NewReader(`{"template_dir": "/typo"}`)); err == nil {
			t.Error("expected error for unknown field 'template_dir', got nil")
		}
	})

	t.Run("rejects malformed json", func(t *testing.T) {
		if _, err := Read(strings.NewReader(`{not valid json}`)); err == nil {
			t.Error("expected error for malformed JSON, got nil")
		}
	})
}
