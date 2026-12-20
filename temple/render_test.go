package temple

import "testing"

func TestRender(t *testing.T) {
	vars := mockLookup(map[string]string{
		"filename": "alu",
		"FILENAME": "ALU",
	})
	env := mockLookup(map[string]string{
		"USER": "julian",
	})

	tests := []struct {
		name    string
		content string
		want    string
	}{
		{
			name:    "renders multiple tags and preserves surrounding text",
			content: "// Author: {{author | $USER}}\nmodule {{filename}}; // {{FILENAME}}\nendmodule\n",
			want:    "// Author: julian\nmodule alu; // ALU\nendmodule\n",
		},
		{
			name:    "plain text without tags is returned unchanged",
			content: "line 1\nline 2\n",
			want:    "line 1\nline 2\n",
		},
		{
			name:    "empty content returns empty string",
			content: "",
			want:    "",
		},
		{
			name:    "unresolved tags emit raw inner content without braces",
			content: "before {{missing}} after",
			want:    "before missing after",
		},
		{
			name:    "concatenation and fallback inside full document",
			content: `package {{filename + "_pkg"}}; // {{license | "MIT"}}`,
			want:    `package alu_pkg; // MIT`,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := Render(tc.content, vars, env)
			if err != nil {
				t.Fatalf("Render() unexpected error: %v", err)
			}
			if got != tc.want {
				t.Errorf("Render() = %q, want %q", got, tc.want)
			}
		})
	}

	t.Run("propagates error when lookup functions are nil", func(t *testing.T) {
		if _, err := Render("{{filename}}", nil, env); err == nil {
			t.Error("expected error for nil lookupVar")
		}
		if _, err := Render("{{$USER}}", vars, nil); err == nil {
			t.Error("expected error for nil lookupEnv")
		}
	})
}
