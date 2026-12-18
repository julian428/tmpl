package template

import (
	"os"
	"path/filepath"
	"testing"
)

func writeTestFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		t.Fatalf("mkdir %s: %v", path, err)
	}
	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		t.Fatalf("write %s: %v", path, err)
	}
}

func TestResolveDir(t *testing.T) {
	t.Run("uses env variable when set", func(t *testing.T) {
		customDir := "/custom/templates"
		t.Setenv("TEMPL_DIR_TEST", customDir)

		got, err := ResolveDir("TEMPL_DIR_TEST")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != customDir {
			t.Errorf("ResolveDir() = %q, want %q", got, customDir)
		}
	})

	t.Run("falls back to HOME/Templates when empty", func(t *testing.T) {
		fakeHome := t.TempDir()
		t.Setenv("TEMPL_DIR_TEST", "")
		t.Setenv("HOME", fakeHome)

		got, err := ResolveDir("TEMPL_DIR_TEST")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		want := filepath.Join(fakeHome, "Templates")
		if got != want {
			t.Errorf("ResolveDir() = %q, want %q", got, want)
		}
	})
}

func TestMapAndFind(t *testing.T) {
	dir := t.TempDir()
	writeTestFile(t, filepath.Join(dir, "module.sv"), "sv-module")
	writeTestFile(t, filepath.Join(dir, "sv", "module.tb.sv"), "sv-testbench")
	writeTestFile(t, filepath.Join(dir, "default.nix"), "generic-nix")
	writeTestFile(t, filepath.Join(dir, "flake.nix"), "exact-flake")
	writeTestFile(t, filepath.Join(dir, "Makefile"), "makefile-content")

	templates, err := Map(dir)
	if err != nil {
		t.Fatalf("Map() unexpected error: %v", err)
	}

	tests := []struct {
		name     string
		filename string
		want     string
	}{
		{
			name:     "matches simple extension",
			filename: "alu.sv",
			want:     "sv-module",
		},
		{
			name:     "matches compound extension in subdirectory",
			filename: "rtl/alu.tb.sv",
			want:     "sv-testbench",
		},
		{
			name:     "no fallback from compound to shorter extension",
			filename: "uart.pkg.sv",
			want:     "",
		},
		{
			name:     "exact filename takes priority over extension",
			filename: "flake.nix",
			want:     "exact-flake",
		},
		{
			name:     "extension match for other nix file",
			filename: "config.nix",
			want:     "generic-nix",
		},
		{
			name:     "exact match for file without extension",
			filename: "Makefile",
			want:     "makefile-content",
		},
		{
			name:     "unrelated file without extension does not match Makefile",
			filename: "README",
			want:     "",
		},
		{
			name:     "unknown extension returns empty content",
			filename: "notes.xyz",
			want:     "",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := Find(templates, tc.filename)
			if err != nil {
				t.Fatalf("Find(%q) unexpected error: %v", tc.filename, err)
			}
			if string(got) != tc.want {
				t.Errorf("Find(%q) = %q, want %q", tc.filename, string(got), tc.want)
			}
		})
	}
}

func TestMapErrorOnMissingDir(t *testing.T) {
	_, err := Map(filepath.Join(t.TempDir(), "does-not-exist"))
	if err == nil {
		t.Fatal("expected error for non-existent directory, got nil")
	}
}

func TestFindInvalidArguments(t *testing.T) {
	if _, err := Find(nil, "alu.sv"); err == nil {
		t.Error("expected error for nil templates map, got nil")
	}
	if _, err := Find(map[string]string{}, ""); err == nil {
		t.Error("expected error for empty filename, got nil")
	}
}
