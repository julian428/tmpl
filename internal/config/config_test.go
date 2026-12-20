package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeConfigFile(t *testing.T, dir, name, content string) string {
	t.Helper()
	p := filepath.Join(dir, name)
	if err := os.MkdirAll(filepath.Dir(p), 0755); err != nil {
		t.Fatalf("mkdir %s: %v", p, err)
	}
	if err := os.WriteFile(p, []byte(content), 0644); err != nil {
		t.Fatalf("write %s: %v", p, err)
	}
	return p
}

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
		if cfg.TemplatesDir != "" {
			t.Errorf("TemplatesDir = %q, want empty", cfg.TemplatesDir)
		}
		if cfg.Variables == nil {
			t.Error("Variables is nil; expected initialized empty map")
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

func TestLoadFromFiles(t *testing.T) {
	t.Run("merges configs in order where later files override earlier ones", func(t *testing.T) {
		dir := t.TempDir()
		sysCfg := writeConfigFile(t, dir, "sys.json", `{
			"templates_dir": "/sys/templates",
			"variables": {"author": "System", "license": "MIT"}
		}`)
		userCfg := writeConfigFile(t, dir, "user.json", `{
			"templates_dir": "/user/templates",
			"variables": {"author": "Julian"}
		}`)

		cfg, err := LoadFromFiles([]string{sysCfg, userCfg})
		if err != nil {
			t.Fatalf("LoadFromFiles() unexpected error: %v", err)
		}
		if cfg.TemplatesDir != "/user/templates" {
			t.Errorf("TemplatesDir = %q, want %q", cfg.TemplatesDir, "/user/templates")
		}
		if cfg.Variables["author"] != "Julian" {
			t.Errorf("author = %q, want %q", cfg.Variables["author"], "Julian")
		}
		if cfg.Variables["license"] != "MIT" {
			t.Errorf("license = %q, want %q (preserved from earlier config)", cfg.Variables["license"], "MIT")
		}
	})

	t.Run("later missing file or omitted templates_dir does not erase earlier templates_dir", func(t *testing.T) {
		dir := t.TempDir()
		sysCfg := writeConfigFile(t, dir, "sys.json", `{"templates_dir": "/sys/templates"}`)
		userCfg := writeConfigFile(t, dir, "user.json", `{"variables": {"author": "Julian"}}`)
		missingCfg := filepath.Join(dir, "does-not-exist.json")

		cfg, err := LoadFromFiles([]string{sysCfg, userCfg, missingCfg})
		if err != nil {
			t.Fatalf("LoadFromFiles() unexpected error: %v", err)
		}
		if cfg.TemplatesDir != "/sys/templates" {
			t.Errorf("TemplatesDir = %q, want %q (must not be wiped by later file)", cfg.TemplatesDir, "/sys/templates")
		}
		if cfg.Variables["author"] != "Julian" {
			t.Errorf("author = %q, want %q", cfg.Variables["author"], "Julian")
		}
	})

	t.Run("returns error on malformed json file", func(t *testing.T) {
		dir := t.TempDir()
		badCfg := writeConfigFile(t, dir, "bad.json", `{broken}`)

		if _, err := LoadFromFiles([]string{badCfg}); err == nil {
			t.Error("expected error for malformed config file, got nil")
		}
	})
}

func TestResolvePathsOrder(t *testing.T) {
	fakeCfgHome := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", fakeCfgHome)
	t.Setenv("TMPL_CONFIG", "/override/tmpl.json")

	paths, err := resolvePaths()
	if err != nil {
		t.Fatalf("resolvePaths() unexpected error: %v", err)
	}
	if len(paths) != 3 {
		t.Fatalf("len(paths) = %d (%v), want 3", len(paths), paths)
	}

	wantUser := filepath.Join(fakeCfgHome, "tmpl", "tmpl.json")
	if paths[0] != "/etc/tmpl/tmpl.json" || paths[1] != wantUser || paths[2] != "/override/tmpl.json" {
		t.Errorf("paths = %v, want [/etc/tmpl/tmpl.json %s /override/tmpl.json] (lowest to highest priority)",
			paths, wantUser)
	}
}
