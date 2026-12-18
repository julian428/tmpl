package template

import "testing"

func TestRender(t *testing.T) {
	tests := []struct {
		name  string
		input string
		vars  map[string]string
		want  string
	}{
		{
			name:  "multiple built-in and custom variables",
			input: "module tb_{{filename}};\n// {{FILENAME}} - {{PARAM}}\nendmodule",
			vars: map[string]string{
				"filename": "alu",
				"FILENAME": "ALU",
				"PARAM":    "width=8",
			},
			want: "module tb_alu;\n// ALU - width=8\nendmodule",
		},
		{
			name:  "preserves unknown tags and SystemVerilog replication syntax",
			input: "assign x = {{4{a}}, b}; // {{unknown}} {{filename}}",
			vars: map[string]string{
				"filename": "alu",
			},
			want: "assign x = {{4{a}}, b}; // {{unknown}} alu",
		},
		{
			name:  "does not recursively expand substituted values",
			input: "{{a}} {{b}}",
			vars: map[string]string{
				"a": "{{b}}",
				"b": "expanded",
			},
			want: "{{b}} expanded",
		},
		{
			name:  "empty template",
			input: "",
			vars: map[string]string{
				"filename": "alu",
			},
			want: "",
		},
		{
			name:  "empty vars map",
			input: "hello {{filename}}",
			vars:  map[string]string{},
			want:  "hello {{filename}}",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := string(Render([]byte(tc.input), tc.vars))
			if got != tc.want {
				t.Errorf("Render() = %q, want %q", got, tc.want)
			}
		})
	}
}
