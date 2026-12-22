package args

import (
	"bytes"
	"os"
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

	t.Run("falls back to HOME/Templates when -d, TMPL_DIR, and config templates_dir are empty", func(t *testing.T) {
		fakeHome := t.TempDir()
		emptyCfg := filepath.Join(fakeHome, "empty.json")
		if err := os.WriteFile(emptyCfg, []byte(`{}`), 0644); err != nil {
			t.Fatalf("write empty config: %v", err)
		}
		t.Setenv("TMPL_DIR", "")
		t.Setenv("HOME", fakeHome)
		var stdout, stderr bytes.Buffer

		got, err := Parse([]string{"-c", emptyCfg, "alu.sv"}, &stdout, &stderr)
		if err != nil {
			t.Fatalf("Parse() unexpected error: %v", err)
		}
		want := filepath.Join(fakeHome, "Templates")
		if got.InputPath != want {
			t.Errorf("InputPath = %q, want %q", got.InputPath, want)
		}
	})

	t.Run("loads templates_dir and variables from -c config and lets CLI flags override", func(t *testing.T) {
		dir := t.TempDir()
		cfgPath := filepath.Join(dir, "tmpl.json")
		if err := os.WriteFile(cfgPath, []byte(`{
			"templates_dir": "/from/config",
			"variables": {"author": "FromConfig", "license": "MIT"}
		}`), 0644); err != nil {
			t.Fatalf("write config: %v", err)
		}
		t.Setenv("TMPL_DIR", "")
		var stdout, stderr bytes.Buffer

		got, err := Parse([]string{"-c", cfgPath, "-D", "author=FromCLI", "alu.sv"}, &stdout, &stderr)
		if err != nil {
			t.Fatalf("Parse() unexpected error: %v", err)
		}
		if got.InputPath != "/from/config" {
			t.Errorf("InputPath = %q, want %q", got.InputPath, "/from/config")
		}
		if got.Vars["author"] != "FromCLI" {
			t.Errorf("author = %q, want %q (-D should override config)", got.Vars["author"], "FromCLI")
		}
		if got.Vars["license"] != "MIT" {
			t.Errorf("license = %q, want %q", got.Vars["license"], "MIT")
		}
	})

	t.Run("rejects invalid -D format, missing -c file, and unknown flags", func(t *testing.T) {
		var stdout, stderr bytes.Buffer
		if _, err := Parse([]string{"-D", "NO_EQUALS", "alu.sv"}, &stdout, &stderr); err == nil {
			t.Error("expected error for -D without '='")
		}
		if _, err := Parse([]string{"-D", "=emptykey", "alu.sv"}, &stdout, &stderr); err == nil {
			t.Error("expected error for -D with empty key")
		}
		if _, err := Parse([]string{"-c", filepath.Join(t.TempDir(), "missing.json"), "alu.sv"}, &stdout, &stderr); err == nil {
			t.Error("expected error for non-existent explicit -c config file")
		}
		if _, err := Parse([]string{"-unknown", "alu.sv"}, &stdout, &stderr); err == nil {
			t.Error("expected error for unknown flag")
		}
	})

	t.Run("help flag prints usage to stdout", func(t *testing.T) {
		var stdout, stderr bytes.Buffer
		got, err := Parse([]string{"-h"}, &stdout, &stderr)
		if err != nil {
			t.Fatalf("Parse(-h) unexpected error: %v", err)
		}
		if !got.Help {
			t.Error("expected Help=true for -h")
		}
		if !strings.Contains(stdout.String(), "Usage: tmpl") {
			t.Errorf("stdout = %q, want usage text", stdout.String())
		}
	})
}

func TestBuildDynamicVars(t *testing.T) {
	lookup := BuildDynamicVars("rtl/tb/alu.tb.sv", Args{
		Vars: map[string]string{
			"city":   "łódź",
			"_under": "val",
			"empty":  "",
			"PARAM":  "32",
		},
	})

	tests := []struct {
		name    string
		key     string
		wantVal string
		wantOK  bool
	}{
		{name: "built-in grandparent", key: "grandparent", wantVal: "rtl", wantOK: true},
		{name: "capitalized grandparent", key: "Grandparent", wantVal: "Rtl", wantOK: true},
		{name: "uppercase grandparent", key: "GRANDPARENT", wantVal: "RTL", wantOK: true},
		{name: "built-in parent", key: "parent", wantVal: "tb", wantOK: true},
		{name: "built-in fullname", key: "fullname", wantVal: "alu.tb.sv", wantOK: true},
		{name: "built-in filename", key: "filename", wantVal: "alu", wantOK: true},
		{name: "uppercase filename", key: "FILENAME", wantVal: "ALU", wantOK: true},
		{name: "capitalized filename", key: "Filename", wantVal: "Alu", wantOK: true},
		{name: "unicode capitalized value", key: "City", wantVal: "Łódź", wantOK: true},
		{name: "unicode uppercase value", key: "CITY", wantVal: "ŁÓDŹ", wantOK: true},
		{name: "non-letter prefix does not falsely capitalize", key: "_Under", wantVal: "", wantOK: false},
		{name: "empty value does not panic on capitalization", key: "Empty", wantVal: "", wantOK: true},
		{name: "exact custom uppercase var", key: "PARAM", wantVal: "32", wantOK: true},
		{name: "unknown var", key: "unknown", wantVal: "", wantOK: false},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			gotVal, gotOK := lookup(tc.key)
			if gotOK != tc.wantOK || gotVal != tc.wantVal {
				t.Errorf("lookup(%q) = (%q, %v), want (%q, %v)", tc.key, gotVal, gotOK, tc.wantVal, tc.wantOK)
			}
		})
	}
}
