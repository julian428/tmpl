package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/julian428/tmpl/internal/args"
)

func setupTemplatesDir(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	files := map[string]string{
		".sv":       "module {{filename}} #(parameter P={{PARAM | \"8\"}}); // parent={{parent}} {{FILENAME}}\nendmodule\n",
		"tb_.sv":    "module {{filename}}; // Author: {{author | $TMPL_TEST_USER | \"bob\"}}\nendmodule\n",
		"flake.nix": "{ description = \"{{Parent}}\"; }\n",
	}
	for name, content := range files {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0644); err != nil {
			t.Fatalf("setup template %s: %v", name, err)
		}
	}
	return dir
}

func TestLookupVar(t *testing.T) {
	vars := map[string]string{
		"filename": "alu",
		"parent":   "rtl",
		"empty":    "",
		"Custom":   "exactVal",
	}

	lookup := args.BuildDynamicVars("rtl/alu.sv", args.Args{Vars: vars})

	tests := []struct {
		name    string
		varname string
		wantVal string
		wantOK  bool
	}{
		{name: "exact lowercase match", varname: "filename", wantVal: "alu", wantOK: true},
		{name: "exact mixed-case match", varname: "Custom", wantVal: "exactVal", wantOK: true},
		{name: "automatic uppercase transform", varname: "FILENAME", wantVal: "ALU", wantOK: true},
		{name: "automatic capitalized transform", varname: "Filename", wantVal: "Alu", wantOK: true},
		{name: "missing variable", varname: "missing", wantVal: "", wantOK: false},
		{name: "empty varname", varname: "", wantVal: "", wantOK: false},
		{name: "capitalized lookup on empty value does not panic", varname: "Empty", wantVal: "", wantOK: true},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			defer func() {
				if r := recover(); r != nil {
					t.Fatalf("lookup(%q) panicked: %v", tc.varname, r)
				}
			}()

			gotVal, gotOK := lookup(tc.varname)
			if gotOK != tc.wantOK || gotVal != tc.wantVal {
				t.Errorf("lookup(%q) = (%q, %v), want (%q, %v)", tc.varname, gotVal, gotOK, tc.wantVal, tc.wantOK)
			}
		})
	}
}

func TestBuildDynamicVars(t *testing.T) {
	a := args.Args{
		Vars: map[string]string{
			"PARAM":    "32",
			"filename": "custom_override",
		},
	}

	lookup := args.BuildDynamicVars("rtl/tb/alu.tb.sv", a)

	if val, ok := lookup("grandparent"); !ok || val != "rtl" {
		t.Errorf("grandparent = (%q, %v), want (%q, true)", val, ok, "rtl")
	}
	if val, ok := lookup("parent"); !ok || val != "tb" {
		t.Errorf("parent = (%q, %v), want (%q, true)", val, ok, "tb")
	}
	if val, ok := lookup("fullname"); !ok || val != "alu.tb.sv" {
		t.Errorf("fullname = (%q, %v), want (%q, true)", val, ok, "alu.tb.sv")
	}
	if val, ok := lookup("filename"); !ok || val != "custom_override" {
		t.Errorf("filename = (%q, %v), want -D override (%q, true)", val, ok, "custom_override")
	}
	if val, ok := lookup("PARAM"); !ok || val != "32" {
		t.Errorf("PARAM = (%q, %v), want (%q, true)", val, ok, "32")
	}
}

func TestEvaluateFile(t *testing.T) {
	t.Run("strips braces on unresolved tags", func(t *testing.T) {
		dir := t.TempDir()
		tpl := filepath.Join(dir, ".sv")
		input := "module {{filename}}; // {{unknown_var}} {{Filename}} {{FILENAME}}\nendmodule\n"
		if err := os.WriteFile(tpl, []byte(input), 0644); err != nil {
			t.Fatalf("write template: %v", err)
		}

		got, err := evaluateFile(tpl, "rtl/alu.sv", args.Args{})
		if err != nil {
			t.Fatalf("evaluateFile() unexpected error: %v", err)
		}
		want := "module alu; // unknown_var Alu ALU\nendmodule\n"
		if got != want {
			t.Errorf("evaluateFile() = %q, want %q", got, want)
		}
	})

	t.Run("does not error on SystemVerilog replication syntax", func(t *testing.T) {
		dir := t.TempDir()
		tpl := filepath.Join(dir, ".sv")
		input := "module {{filename}};\n  assign x = {{4{a}}, b};\nendmodule\n"
		if err := os.WriteFile(tpl, []byte(input), 0644); err != nil {
			t.Fatalf("write template: %v", err)
		}

		got, err := evaluateFile(tpl, "rtl/alu.sv", args.Args{})
		if err != nil {
			t.Fatalf("evaluateFile() unexpected error: %v", err)
		}
		want := "module alu;\n  assign x = 4{a, b};\nendmodule\n"
		if got != want {
			t.Errorf("evaluateFile() = %q, want %q", got, want)
		}
	})
}

func TestRun(t *testing.T) {
	t.Run("creates templated files and empty fallback file", func(t *testing.T) {
		templDir := setupTemplatesDir(t)
		outDir := t.TempDir()
		emptyCfg := filepath.Join(outDir, "empty.json")
		if err := os.WriteFile(emptyCfg, []byte(`{}`), 0644); err != nil {
			t.Fatalf("write empty config: %v", err)
		}
		t.Setenv("TMPL_TEST_USER", "julian")

		svFile := filepath.Join(outDir, "alu.sv")
		tbFile := filepath.Join(outDir, "tb_alu.sv")
		emptyFile := filepath.Join(outDir, "notes.txt")

		var stdout, stderr bytes.Buffer
		err := run([]string{"-c", emptyCfg, "-d", templDir, "-D", "PARAM=16", svFile, tbFile, emptyFile}, &stdout, &stderr)
		if err != nil {
			t.Fatalf("run() unexpected error: %v", err)
		}

		gotSV, _ := os.ReadFile(svFile)
		if !strings.Contains(string(gotSV), "module alu #(parameter P=16);") || !strings.Contains(string(gotSV), "ALU") {
			t.Errorf("alu.sv = %q, want rendered module with P=16 and ALU", string(gotSV))
		}

		gotTB, _ := os.ReadFile(tbFile)
		wantTB := "module tb_alu; // Author: julian\nendmodule\n"
		if string(gotTB) != wantTB {
			t.Errorf("tb_alu.sv = %q, want %q", string(gotTB), wantTB)
		}

		gotEmpty, err := os.ReadFile(emptyFile)
		if err != nil {
			t.Fatalf("read empty fallback file: %v", err)
		}
		if len(gotEmpty) != 0 {
			t.Errorf("notes.txt = %q, want empty file", string(gotEmpty))
		}
	})

	t.Run("protects existing files unless -f is passed", func(t *testing.T) {
		templDir := setupTemplatesDir(t)
		target := filepath.Join(t.TempDir(), "alu.sv")
		if err := os.WriteFile(target, []byte("original"), 0644); err != nil {
			t.Fatalf("setup target: %v", err)
		}

		var stdout, stderr bytes.Buffer
		if err := run([]string{"-d", templDir, target}, &stdout, &stderr); err == nil {
			t.Fatal("expected error when overwriting without -f")
		}
		got, _ := os.ReadFile(target)
		if string(got) != "original" {
			t.Errorf("file was modified without -f: %q", string(got))
		}

		if err := run([]string{"-d", templDir, "-f", target}, &stdout, &stderr); err != nil {
			t.Fatalf("run(-f) unexpected error: %v", err)
		}
		got, _ = os.ReadFile(target)
		if !strings.Contains(string(got), "module alu") {
			t.Errorf("file was not overwritten with -f: %q", string(got))
		}
	})

	t.Run("list flag outputs templates to stdout", func(t *testing.T) {
		templDir := setupTemplatesDir(t)
		var stdout, stderr bytes.Buffer

		if err := run([]string{"-d", templDir, "-l"}, &stdout, &stderr); err != nil {
			t.Fatalf("run(-l) unexpected error: %v", err)
		}
		if !strings.Contains(stdout.String(), ".sv") || !strings.Contains(stdout.String(), "flake.nix") {
			t.Errorf("stdout = %q, want template list", stdout.String())
		}
	})

	t.Run("eval path flag (-p) prints matched template", func(t *testing.T) {
		templDir := setupTemplatesDir(t)
		var stdout, stderr bytes.Buffer

		if err := run([]string{"-d", templDir, "-p", "rtl/alu.sv"}, &stdout, &stderr); err != nil {
			t.Fatalf("run(-p) unexpected error: %v", err)
		}
		if !strings.Contains(stdout.String(), ".sv") {
			t.Errorf("stdout = %q, want matched .sv template path", stdout.String())
		}
	})

	t.Run("eval string flag (-s) prints evaluated expression", func(t *testing.T) {
		var stdout, stderr bytes.Buffer
		if err := run([]string{"-D", "name=world", "-s", `"hello " + Name`}, &stdout, &stderr); err != nil {
			t.Fatalf("run(-s) unexpected error: %v", err)
		}
		if stdout.String() != "hello World\n" {
			t.Errorf("stdout = %q, want %q", stdout.String(), "hello World\n")
		}
	})

	t.Run("eval file flag (-e) compiles file to stdout", func(t *testing.T) {
		src := filepath.Join(t.TempDir(), "alu.sv")
		if err := os.WriteFile(src, []byte("module {{filename}}; endmodule\n"), 0644); err != nil {
			t.Fatalf("setup file: %v", err)
		}

		var stdout, stderr bytes.Buffer
		if err := run([]string{"-e", src}, &stdout, &stderr); err != nil {
			t.Fatalf("run(-e) unexpected error: %v", err)
		}
		if stdout.String() != "module alu; endmodule\n" {
			t.Errorf("stdout = %q, want %q", stdout.String(), "module alu; endmodule\n")
		}
	})

	t.Run("help flag exits cleanly even if TMPL_DIR does not exist", func(t *testing.T) {
		t.Setenv("TMPL_DIR", filepath.Join(t.TempDir(), "nonexistent"))
		var stdout, stderr bytes.Buffer

		if err := run([]string{"-h"}, &stdout, &stderr); err != nil {
			t.Fatalf("run(-h) unexpected error: %v", err)
		}
		if !strings.Contains(stdout.String(), "Usage: tmpl") {
			t.Errorf("stdout = %q, want Usage output", stdout.String())
		}
	})

	t.Run("errors when flags given without files", func(t *testing.T) {
		templDir := setupTemplatesDir(t)
		var stdout, stderr bytes.Buffer
		if err := run([]string{"-d", templDir, "-f"}, &stdout, &stderr); err == nil {
			t.Error("expected error when no output files were given")
		}
	})
}
