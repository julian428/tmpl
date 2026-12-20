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

func TestParseFilePath(t *testing.T) {
	tests := []struct {
		name       string
		path       string
		wantParent string
		wantBase   string
		wantName   string
		wantExt    string
	}{
		{
			name:       "nested compound extension",
			path:       "rtl/tb/alu.tb.sv",
			wantParent: "tb",
			wantBase:   "alu.tb.sv",
			wantName:   "alu",
			wantExt:    ".tb.sv",
		},
		{
			name:       "dot in parent directory",
			path:       "v1.0/rtl/alu.sv",
			wantParent: "rtl",
			wantBase:   "alu.sv",
			wantName:   "alu",
			wantExt:    ".sv",
		},
		{
			name:       "no extension",
			path:       "build/Makefile",
			wantParent: "build",
			wantBase:   "Makefile",
			wantName:   "Makefile",
			wantExt:    "",
		},
		{
			name:       "dotfile",
			path:       "/tmp/.env",
			wantParent: "tmp",
			wantBase:   ".env",
			wantName:   ".env",
			wantExt:    ".env",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			parent, base, name, ext := ParseFilePath(tc.path)
			if parent != tc.wantParent || base != tc.wantBase || name != tc.wantName || ext != tc.wantExt {
				t.Errorf("ParseFilePath(%q) = (%q, %q, %q, %q), want (%q, %q, %q, %q)",
					tc.path, parent, base, name, ext, tc.wantParent, tc.wantBase, tc.wantName, tc.wantExt)
			}
		})
	}

	t.Run("bare filename resolves parent to working directory name", func(t *testing.T) {
		wd, err := os.Getwd()
		if err != nil {
			t.Fatalf("Getwd: %v", err)
		}
		parent, base, name, ext := ParseFilePath("alu.sv")
		wantParent := filepath.Base(wd)
		if parent != wantParent || base != "alu.sv" || name != "alu" || ext != ".sv" {
			t.Errorf("ParseFilePath(alu.sv) = (%q, %q, %q, %q), want (%q, alu.sv, alu, .sv)",
				parent, base, name, ext, wantParent)
		}
	})
}

func TestParse(t *testing.T) {
	t.Run("indexes files recursively by basename", func(t *testing.T) {
		dir := t.TempDir()
		svPath := filepath.Join(dir, "sv", ".sv")
		tbPath := filepath.Join(dir, "sv", "tb_.sv")
		flakePath := filepath.Join(dir, "flake.nix")

		writeTestFile(t, svPath, "sv")
		writeTestFile(t, tbPath, "tb")
		writeTestFile(t, flakePath, "flake")

		got, err := Parse(dir)
		if err != nil {
			t.Fatalf("Parse() unexpected error: %v", err)
		}

		if got[".sv"] != svPath {
			t.Errorf("got[.sv] = %q, want %q", got[".sv"], svPath)
		}
		if got["tb_.sv"] != tbPath {
			t.Errorf("got[tb_.sv] = %q, want %q", got["tb_.sv"], tbPath)
		}
		if got["flake.nix"] != flakePath {
			t.Errorf("got[flake.nix] = %q, want %q", got["flake.nix"], flakePath)
		}
	})

	t.Run("errors on empty or missing path", func(t *testing.T) {
		if _, err := Parse(""); err == nil {
			t.Error("expected error for empty path")
		}
		if _, err := Parse(filepath.Join(t.TempDir(), "missing")); err == nil {
			t.Error("expected error for missing directory")
		}
	})
}
