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
	wd, err := os.Getwd()
	if err != nil {
		t.Fatalf("Getwd: %v", err)
	}
	wdBase := filepath.Base(wd)
	wdParent := filepath.Base(filepath.Dir(wd))

	tests := []struct {
		name            string
		path            string
		wantGrandParent string
		wantParent      string
		wantBase        string
		wantName        string
		wantExt         string
	}{
		{
			name:            "nested compound extension",
			path:            "rtl/tb/alu.tb.sv",
			wantGrandParent: "rtl",
			wantParent:      "tb",
			wantBase:        "alu.tb.sv",
			wantName:        "alu",
			wantExt:         ".tb.sv",
		},
		{
			name:            "dot in grandparent directory",
			path:            "v1.0/rtl/alu.sv",
			wantGrandParent: "v1.0",
			wantParent:      "rtl",
			wantBase:        "alu.sv",
			wantName:        "alu",
			wantExt:         ".sv",
		},
		{
			name:            "single-level relative path resolves grandparent from cwd",
			path:            "build/Makefile",
			wantGrandParent: wdBase,
			wantParent:      "build",
			wantBase:        "Makefile",
			wantName:        "Makefile",
			wantExt:         "",
		},
		{
			name:            "dotfile under root subdirectory",
			path:            "/tmp/.env",
			wantGrandParent: "/",
			wantParent:      "tmp",
			wantBase:        ".env",
			wantName:        ".env",
			wantExt:         ".env",
		},
		{
			name:            "bare filename resolves parent and grandparent from cwd",
			path:            "alu.sv",
			wantGrandParent: wdParent,
			wantParent:      wdBase,
			wantBase:        "alu.sv",
			wantName:        "alu",
			wantExt:         ".sv",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			info, err := ParseFilePath(tc.path)
			if err != nil {
				t.Fatalf("ParseFilePath(%q) unexpected error: %v", tc.path, err)
			}
			wantAbs, err := filepath.Abs(tc.path)
			if err != nil {
				t.Fatalf("Abs(%q): %v", tc.path, err)
			}
			if info.AbsPath != wantAbs ||
				info.GrandParent != tc.wantGrandParent ||
				info.Parent != tc.wantParent ||
				info.Base != tc.wantBase ||
				info.Name != tc.wantName ||
				info.Extension != tc.wantExt {
				t.Errorf("ParseFilePath(%q) = %+v, want {AbsPath:%q GrandParent:%q Parent:%q Base:%q Name:%q Extension:%q}",
					tc.path, info, wantAbs, tc.wantGrandParent, tc.wantParent, tc.wantBase, tc.wantName, tc.wantExt)
			}
		})
	}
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
