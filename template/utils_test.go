package template

import "testing"

func TestExtractExtension(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{name: "simple extension", input: "alu.sv", want: ".sv"},
		{name: "compound extension", input: "alu.tb.sv", want: ".tb.sv"},
		{name: "package extension", input: "uart.pkg.sv", want: ".pkg.sv"},
		{name: "no extension", input: "Makefile", want: ""},
		{name: "dotfile", input: ".gitignore", want: ".gitignore"},
		{name: "empty string", input: "", want: ""},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := ExtractExtension(tc.input)
			if got != tc.want {
				t.Errorf("ExtractExtension(%q) = %q, want %q", tc.input, got, tc.want)
			}
		})
	}
}

func TestFileInfo(t *testing.T) {
	tests := []struct {
		name     string
		path     string
		wantBase string
		wantName string
		wantExt  string
	}{
		{
			name:     "simple file",
			path:     "alu.sv",
			wantBase: "alu.sv",
			wantName: "alu",
			wantExt:  ".sv",
		},
		{
			name:     "nested compound extension",
			path:     "rtl/tb/alu.tb.sv",
			wantBase: "alu.tb.sv",
			wantName: "alu",
			wantExt:  ".tb.sv",
		},
		{
			name:     "dot in parent directory",
			path:     "v1.0/rtl/alu.sv",
			wantBase: "alu.sv",
			wantName: "alu",
			wantExt:  ".sv",
		},
		{
			name:     "no extension",
			path:     "build/Makefile",
			wantBase: "Makefile",
			wantName: "Makefile",
			wantExt:  "",
		},
		{
			name:     "dotfile",
			path:     "/tmp/.env",
			wantBase: ".env",
			wantName: ".env",
			wantExt:  ".env",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			gotBase, gotName, gotExt := FileInfo(tc.path)
			if gotBase != tc.wantBase || gotName != tc.wantName || gotExt != tc.wantExt {
				t.Errorf("FileInfo(%q) = (%q, %q, %q), want (%q, %q, %q)",
					tc.path, gotBase, gotName, gotExt, tc.wantBase, tc.wantName, tc.wantExt)
			}
		})
	}
}
