package template

import "testing"

func mockEnv(m map[string]string) func(string) (string, bool) {
	return func(key string) (string, bool) {
		val, ok := m[key]
		return val, ok
	}
}

func TestRender(t *testing.T) {
	defaultEnv := mockEnv(map[string]string{
		"USER":      "julian",
		"EMPTY_ENV": "",
	})

	tests := []struct {
		name      string
		input     string
		vars      map[string]string
		lookupEnv func(string) (string, bool)
		want      string
	}{
		// Basic variables & text preservation
		{
			name:      "multiple built-in and custom variables",
			input:     "module tb_{{filename}};\n// {{FILENAME}} - {{PARAM}}\nendmodule\n",
			vars:      map[string]string{"filename": "alu", "FILENAME": "ALU", "PARAM": "width=8"},
			lookupEnv: defaultEnv,
			want:      "module tb_alu;\n// ALU - width=8\nendmodule\n",
		},
		{
			name:      "template without any tags is preserved verbatim",
			input:     "plain text\nsecond line\n",
			vars:      map[string]string{"filename": "alu"},
			lookupEnv: defaultEnv,
			want:      "plain text\nsecond line\n",
		},
		{
			name:      "whitespace inside tags",
			input:     "file={{ filename }} user={{ $USER }}",
			vars:      map[string]string{"filename": "alu"},
			lookupEnv: defaultEnv,
			want:      "file=alu user=julian",
		},
		{
			name:      "empty template",
			input:     "",
			vars:      map[string]string{"filename": "alu"},
			lookupEnv: defaultEnv,
			want:      "",
		},
		{
			name:      "empty vars map",
			input:     "hello {{filename}}",
			vars:      map[string]string{},
			lookupEnv: defaultEnv,
			want:      "hello {{filename}}",
		},
		{
			name:      "nil lookupEnv still resolves vars and literals",
			input:     "{{filename}} {{$USER || \"fallback\"}}",
			vars:      map[string]string{"filename": "alu"},
			lookupEnv: nil,
			want:      "alu fallback",
		},
		{
			name:      "preserves unknown tags and SystemVerilog replication syntax",
			input:     "assign x = {{4{a}}, b}; // {{unknown}} {{filename}}",
			vars:      map[string]string{"filename": "alu"},
			lookupEnv: defaultEnv,
			want:      "assign x = {{4{a}}, b}; // {{unknown}} alu",
		},
		{
			name:      "triple braces around valid tag",
			input:     "{{{filename}}}",
			vars:      map[string]string{"filename": "alu"},
			lookupEnv: defaultEnv,
			want:      "{alu}",
		},
		{
			name:      "unclosed opening braces before valid tag",
			input:     "assign x = {{4{a}, {{filename}}};",
			vars:      map[string]string{"filename": "alu"},
			lookupEnv: defaultEnv,
			want:      "assign x = {{4{a}, alu};",
		},
		{
			name:      "does not recursively expand substituted values",
			input:     "{{a}} {{b}}",
			vars:      map[string]string{"a": "{{b}}", "b": "expanded"},
			lookupEnv: defaultEnv,
			want:      "{{b}} expanded",
		},

		// Environment variables
		{
			name:      "resolves environment variable",
			input:     "Author: {{$USER}}",
			vars:      map[string]string{},
			lookupEnv: defaultEnv,
			want:      "Author: julian",
		},
		{
			name:      "unresolved environment variable stays untouched",
			input:     "Val: {{$NO_SUCH_VAR}}",
			vars:      map[string]string{},
			lookupEnv: defaultEnv,
			want:      "Val: {{$NO_SUCH_VAR}}",
		},
		{
			name:      "empty environment variable falls through to next fallback",
			input:     "Val: {{$EMPTY_ENV || \"fallback\"}}",
			vars:      map[string]string{},
			lookupEnv: defaultEnv,
			want:      "Val: fallback",
		},
		{
			name:      "invalid env identifier stays untouched",
			input:     "{{$}} {{$123BAD}}",
			vars:      map[string]string{},
			lookupEnv: mockEnv(map[string]string{"": "nope", "123BAD": "nope"}),
			want:      "{{$}} {{$123BAD}}",
		},

		// String literals
		{
			name:      "standalone string literal",
			input:     "Hello {{\"text\"}}!",
			vars:      map[string]string{},
			lookupEnv: defaultEnv,
			want:      "Hello text!",
		},
		{
			name:      "empty string literal as intentional fallback",
			input:     "prefix[{{missing || \"\"}}]suffix",
			vars:      map[string]string{},
			lookupEnv: defaultEnv,
			want:      "prefix[]suffix",
		},
		{
			name:      "escaped quotes and backslashes in literal",
			input:     `{{"say \"hi\" \\ end"}}`,
			vars:      map[string]string{},
			lookupEnv: defaultEnv,
			want:      `say "hi" \ end`,
		},
		{
			name:      "single quotes and backticks are not string literals",
			input:     "{{'a'}} {{`raw`}}",
			vars:      map[string]string{},
			lookupEnv: defaultEnv,
			want:      "{{'a'}} {{`raw`}}",
		},
		{
			name:      "malformed quotes stay untouched",
			input:     `{{""}} {{"}} {{"unclosed}} {{"a" "b"}}`,
			vars:      map[string]string{},
			lookupEnv: defaultEnv,
			want:      ` {{"}} {{"unclosed}} {{"a" "b"}}`,
		},

		// Fallback chains
		{
			name:      "fallback chain prefers var over env and literal",
			input:     "{{username || $USER || \"bob\"}}",
			vars:      map[string]string{"username": "alice"},
			lookupEnv: defaultEnv,
			want:      "alice",
		},
		{
			name:      "fallback chain falls through empty var to env",
			input:     "{{username || $USER || \"bob\"}}",
			vars:      map[string]string{"username": ""},
			lookupEnv: defaultEnv,
			want:      "julian",
		},
		{
			name:      "fallback chain falls through missing var and env to literal",
			input:     "{{username || $MISSING_ENV || \"bob\"}}",
			vars:      map[string]string{},
			lookupEnv: defaultEnv,
			want:      "bob",
		},
		{
			name:      "fallback chain with no resolved terms stays untouched",
			input:     "{{missing1 || $MISSING_ENV}}",
			vars:      map[string]string{},
			lookupEnv: defaultEnv,
			want:      "{{missing1 || $MISSING_ENV}}",
		},
		{
			name:      "invalid syntax in any fallback branch rejects entire tag",
			input:     "{{filename || 4{a}} {{filename || }} {{ || \"bob\"}}",
			vars:      map[string]string{"filename": "alu"},
			lookupEnv: defaultEnv,
			want:      "{{filename || 4{a}} {{filename || }} {{ || \"bob\"}}",
		},

		// Quote-aware scanning & splitting (inQuotes)
		{
			name:      "fallback operator inside string literal",
			input:     `{{missing || "a || b"}}`,
			vars:      map[string]string{},
			lookupEnv: defaultEnv,
			want:      "a || b",
		},
		{
			name:      "closing braces inside string literal",
			input:     `{{missing || "foo }} bar"}}`,
			vars:      map[string]string{},
			lookupEnv: defaultEnv,
			want:      "foo }} bar",
		},
		{
			name:      "opening braces inside string literal",
			input:     `{{"foo {{ bar"}}`,
			vars:      map[string]string{},
			lookupEnv: defaultEnv,
			want:      "foo {{ bar",
		},
		{
			name:      "escaped quote before closing braces inside literal",
			input:     `{{"a \"}} b"}}`,
			vars:      map[string]string{},
			lookupEnv: defaultEnv,
			want:      `a "}} b`,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := string(Render([]byte(tc.input), tc.vars, tc.lookupEnv))
			if got != tc.want {
				t.Errorf("Render(%q) = %q, want %q", tc.input, got, tc.want)
			}
		})
	}
}
