package args

import (
	"bytes"
	"path/filepath"
	"strings"
	"testing"
)

func TestParse(t *testing.T) {
	t.Run("errors on empty args", func(t *testing.T) {
		var stdout, stderr bytes.Buffer
		if _, err := Parse(nil, &stdout, &stderr); err == nil {
			t.Fatal("expected error for nil args, got nil")
		}
		if _, err := Parse([]string{}, &stdout, &stderr); err == nil {
			t.Fatal("expected error for empty args, got nil")
		}
	})

	t.Run("parses flags, custom vars, and output paths", func(t *testing.T) {
		var stdout, stderr bytes.Buffer
		got, err := Parse([]string{
			"-d", "/custom/dir",
			"-f",
			"-l",
			"-e",
			"-p",
			"-s", "filename",
			"-D", "PARAM=16",
			"-D", "EXPR=a=b",
			"alu.sv", "tb_alu.sv",
		}, &stdout, &stderr)
		if err != nil {
			t.Fatalf("Parse() unexpected error: %v", err)
		}

		if got.InputPath != "/custom/dir" {
			t.Errorf("InputPath = %q, want %q", got.InputPath, "/custom/dir")
		}
		if !got.Force || !got.List || !got.EvalFile || !got.EvalPath {
			t.Errorf("flags = (Force:%v, List:%v, EvalFile:%v, EvalPath:%v), want all true",
				got.Force, got.List, got.EvalFile, got.EvalPath)
		}
		if got.EvalString != "filename" {
			t.Errorf("EvalString = %q, want %q", got.EvalString, "filename")
		}
		if got.Vars["PARAM"] != "16" || got.Vars["EXPR"] != "a=b" {
			t.Errorf("Vars = %v, want PARAM=16 and EXPR=a=b", got.Vars)
		}
		if len(got.OutputPaths) != 2 || got.OutputPaths[0] != "alu.sv" || got.OutputPaths[1] != "tb_alu.sv" {
			t.Errorf("OutputPaths = %v, want [alu.sv tb_alu.sv]", got.OutputPaths)
		}
	})

	t.Run("uses TMPL_DIR when -d is not provided", func(t *testing.T) {
		t.Setenv("TMPL_DIR", "/env/templates")
		var stdout, stderr bytes.Buffer

		got, err := Parse([]string{"alu.sv"}, &stdout, &stderr)
		if err != nil {
			t.Fatalf("Parse() unexpected error: %v", err)
		}
		if got.InputPath != "/env/templates" {
			t.Errorf("InputPath = %q, want %q", got.InputPath, "/env/templates")
		}
	})

	t.Run("falls back to HOME/Templates when -d and TMPL_DIR are empty", func(t *testing.T) {
		fakeHome := t.TempDir()
		t.Setenv("TMPL_DIR", "")
		t.Setenv("HOME", fakeHome)
		var stdout, stderr bytes.Buffer

		got, err := Parse([]string{"alu.sv"}, &stdout, &stderr)
		if err != nil {
			t.Fatalf("Parse() unexpected error: %v", err)
		}
		want := filepath.Join(fakeHome, "Templates")
		if got.InputPath != want {
			t.Errorf("InputPath = %q, want %q", got.InputPath, want)
		}
	})

	t.Run("rejects invalid -D format and unknown flags", func(t *testing.T) {
		var stdout, stderr bytes.Buffer
		if _, err := Parse([]string{"-D", "NO_EQUALS", "alu.sv"}, &stdout, &stderr); err == nil {
			t.Error("expected error for -D without '='")
		}
		if _, err := Parse([]string{"-D", "=emptykey", "alu.sv"}, &stdout, &stderr); err == nil {
			t.Error("expected error for -D with empty key")
		}
		if _, err := Parse([]string{"-unknown", "alu.sv"}, &stdout, &stderr); err == nil {
			t.Error("expected error for unknown flag")
		}
	})

	t.Run("help flag prints usage to stdout", func(t *testing.T) {
		var stdout, stderr bytes.Buffer
		_, err := Parse([]string{"-h"}, &stdout, &stderr)
		if err != nil {
			t.Fatalf("Parse(-h) unexpected error: %v", err)
		}
		if !strings.Contains(stdout.String(), "Usage: tmpl") {
			t.Errorf("stdout = %q, want usage text", stdout.String())
		}
	})
}
