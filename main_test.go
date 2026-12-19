package main

import (
	"bytes"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestListDirectories(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected error
	}{
		{name: "Empty directory", input: "", expected: nil},
		{name: "Current directory", input: ".", expected: nil},
		{name: "Root directory", input: "/", expected: nil},
		{name: "Non-existent directory", input: filepath.Join(t.TempDir(), "missing"), expected: os.ErrNotExist},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			result := listDirectory(tc.input, io.Discard)
			if !errors.Is(result, tc.expected) {
				t.Errorf("got %v, expected %v", result, tc.expected)
			}
		})
	}
}

func TestVariablesSet(t *testing.T) {
	vars := make(variables)

	if err := vars.Set("PARAM=test"); err != nil {
		t.Fatalf("Set(valid) unexpected error: %v", err)
	}
	if vars["PARAM"] != "test" {
		t.Errorf("vars[PARAM] = %q, want %q", vars["PARAM"], "test")
	}

	if err := vars.Set("EXPR=a=b=c"); err != nil {
		t.Fatalf("Set(value with =) unexpected error: %v", err)
	}
	if vars["EXPR"] != "a=b=c" {
		t.Errorf("vars[EXPR] = %q, want %q", vars["EXPR"], "a=b=c")
	}

	if err := vars.Set("NO_EQUALS"); err == nil {
		t.Error("expected error for missing '='")
	}
	if err := vars.Set("=emptykey"); err == nil {
		t.Error("expected error for empty key")
	}
}

func TestBuildVars(t *testing.T) {
	fixedTime := time.Date(2026, 12, 18, 14, 30, 5, 0, time.UTC)
	vars := buildVars("rtl/tb/alu.tb.sv", fixedTime)

	want := map[string]string{
		"fullname": "alu.tb.sv",
		"FULLNAME": "ALU.TB.SV",
		"filename": "alu",
		"FILENAME": "ALU",
		"time":     "14:30:05",
		"date":     "2026-12-18",
		"datetime": "2026-12-18 14:30:05",
	}

	for k, wantVal := range want {
		if got := vars[k]; got != wantVal {
			t.Errorf("vars[%q] = %q, want %q", k, got, wantVal)
		}
	}
}

func setupTemplatesDir(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	files := map[string]string{
		"module.sv":    "module {{filename}} #(parameter P={{PARAM}}); // {{FILENAME}}\nendmodule\n",
		"module.tb.sv": "module tb_{{filename}}; {{filename}} dut(); endmodule\n",
	}
	for name, content := range files {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0644); err != nil {
			t.Fatalf("setup template %s: %v", name, err)
		}
	}
	return dir
}

func TestRun(t *testing.T) {
	t.Run("creates multiple files with templates and empty fallback", func(t *testing.T) {
		templDir := setupTemplatesDir(t)
		outDir := t.TempDir()

		svFile := filepath.Join(outDir, "alu.sv")
		tbFile := filepath.Join(outDir, "alu.tb.sv")
		emptyFile := filepath.Join(outDir, "notes.txt")

		var stdout, stderr bytes.Buffer
		err := run([]string{"-d", templDir, "-D", "PARAM=16", svFile, tbFile, emptyFile}, &stdout, &stderr)
		if err != nil {
			t.Fatalf("run() unexpected error: %v", err)
		}

		gotSV, err := os.ReadFile(svFile)
		if err != nil {
			t.Fatalf("read %s: %v", svFile, err)
		}
		wantSV := "module alu #(parameter P=16); // ALU\nendmodule\n"
		if string(gotSV) != wantSV {
			t.Errorf("alu.sv = %q, want %q", string(gotSV), wantSV)
		}

		gotTB, err := os.ReadFile(tbFile)
		if err != nil {
			t.Fatalf("read %s: %v", tbFile, err)
		}
		wantTB := "module tb_alu; alu dut(); endmodule\n"
		if string(gotTB) != wantTB {
			t.Errorf("alu.tb.sv = %q, want %q", string(gotTB), wantTB)
		}

		gotEmpty, err := os.ReadFile(emptyFile)
		if err != nil {
			t.Fatalf("read %s: %v", emptyFile, err)
		}
		if len(gotEmpty) != 0 {
			t.Errorf("notes.txt = %q, want empty", string(gotEmpty))
		}
	})

	t.Run("custom -D overrides built-in filename variable", func(t *testing.T) {
		templDir := setupTemplatesDir(t)
		outFile := filepath.Join(t.TempDir(), "alu.tb.sv")

		var stdout, stderr bytes.Buffer
		err := run([]string{"-d", templDir, "-D", "filename=custom_core", outFile}, &stdout, &stderr)
		if err != nil {
			t.Fatalf("run() unexpected error: %v", err)
		}

		got, _ := os.ReadFile(outFile)
		want := "module tb_custom_core; custom_core dut(); endmodule\n"
		if string(got) != want {
			t.Errorf("got %q, want %q", string(got), want)
		}
	})

	t.Run("renders env variables and fallbacks end-to-end", func(t *testing.T) {
		templDir := t.TempDir()
		tmpl := "// Author: {{author || $TMPL_TEST_USER || \"anonymous\"}}\n// Tag: {{\"literal\"}}\n"
		if err := os.WriteFile(filepath.Join(templDir, "header.txt"), []byte(tmpl), 0644); err != nil {
			t.Fatalf("setup template: %v", err)
		}

		t.Setenv("TMPL_TEST_USER", "julian")
		outDir := t.TempDir()

		envFile := filepath.Join(outDir, "from_env.txt")
		var stdout, stderr bytes.Buffer
		if err := run([]string{"-d", templDir, envFile}, &stdout, &stderr); err != nil {
			t.Fatalf("run() unexpected error: %v", err)
		}
		gotEnv, _ := os.ReadFile(envFile)
		wantEnv := "// Author: julian\n// Tag: literal\n"
		if string(gotEnv) != wantEnv {
			t.Errorf("from_env.txt = %q, want %q", string(gotEnv), wantEnv)
		}

		overrideFile := filepath.Join(outDir, "from_flag.txt")
		if err := run([]string{"-d", templDir, "-D", "author=alice", overrideFile}, &stdout, &stderr); err != nil {
			t.Fatalf("run() unexpected error: %v", err)
		}
		gotFlag, _ := os.ReadFile(overrideFile)
		wantFlag := "// Author: alice\n// Tag: literal\n"
		if string(gotFlag) != wantFlag {
			t.Errorf("from_flag.txt = %q, want %q", string(gotFlag), wantFlag)
		}
	})

	t.Run("partial failure still creates remaining files", func(t *testing.T) {
		templDir := setupTemplatesDir(t)
		outDir := t.TempDir()

		existing := filepath.Join(outDir, "existing.sv")
		if err := os.WriteFile(existing, []byte("keep me"), 0644); err != nil {
			t.Fatalf("setup existing: %v", err)
		}
		fresh := filepath.Join(outDir, "fresh.tb.sv")

		var stdout, stderr bytes.Buffer
		err := run([]string{"-d", templDir, existing, fresh}, &stdout, &stderr)
		if err == nil {
			t.Fatal("expected error when one file already exists, got nil")
		}

		gotExisting, _ := os.ReadFile(existing)
		if string(gotExisting) != "keep me" {
			t.Errorf("existing file was overwritten: %q", string(gotExisting))
		}

		gotFresh, err := os.ReadFile(fresh)
		if err != nil {
			t.Fatalf("expected second file to be created despite first failing: %v", err)
		}
		if !strings.Contains(string(gotFresh), "tb_fresh") {
			t.Errorf("fresh.tb.sv = %q, expected rendered testbench", string(gotFresh))
		}
	})

	t.Run("force flag overwrites existing file", func(t *testing.T) {
		templDir := setupTemplatesDir(t)
		target := filepath.Join(t.TempDir(), "alu.tb.sv")
		if err := os.WriteFile(target, []byte("old"), 0644); err != nil {
			t.Fatalf("setup target: %v", err)
		}

		var stdout, stderr bytes.Buffer
		if err := run([]string{"-d", templDir, "-f", target}, &stdout, &stderr); err != nil {
			t.Fatalf("run(-f) unexpected error: %v", err)
		}

		got, _ := os.ReadFile(target)
		if !strings.Contains(string(got), "tb_alu") {
			t.Errorf("expected overwritten template content, got %q", string(got))
		}
	})

	t.Run("list flag prints templates to stdout", func(t *testing.T) {
		templDir := setupTemplatesDir(t)
		var stdout, stderr bytes.Buffer

		if err := run([]string{"-d", templDir, "-l"}, &stdout, &stderr); err != nil {
			t.Fatalf("run(-l) unexpected error: %v", err)
		}

		out := stdout.String()
		if !strings.Contains(out, "module.sv") || !strings.Contains(out, "module.tb.sv") {
			t.Errorf("stdout = %q, want output containing module.sv and module.tb.sv", out)
		}
	})

	t.Run("help flag returns nil without error", func(t *testing.T) {
		var stdout, stderr bytes.Buffer
		if err := run([]string{"-h"}, &stdout, &stderr); err != nil {
			t.Fatalf("run(-h) unexpected error: %v", err)
		}
		if !strings.Contains(stdout.String(), "Usage:") {
			t.Errorf("stdout = %q, expected Usage text", stdout.String())
		}
	})

	t.Run("errors on missing args, unknown flag, or flags without files", func(t *testing.T) {
		var stdout, stderr bytes.Buffer
		if err := run(nil, &stdout, &stderr); err == nil {
			t.Error("expected error for nil args")
		}
		if err := run([]string{"-f"}, &stdout, &stderr); err == nil {
			t.Error("expected error when no files provided without -l")
		}
		if err := run([]string{"-unknown-flag", "a.sv"}, &stdout, &stderr); err == nil {
			t.Error("expected error for unknown flag")
		}
	})
}
