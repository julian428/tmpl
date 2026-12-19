package temple

import "testing"

func mockLookup(m map[string]string) func(string) (string, bool) {
	return func(key string) (string, bool) {
		val, ok := m[key]
		return val, ok
	}
}

func TestCompile(t *testing.T) {
	env := mockLookup(map[string]string{
		"USER":      "julian",
		"USER2":     "julian2",
		"EMPTY_ENV": "",
	})

	tests := []struct {
		name      string
		expr      string
		vars      map[string]string
		lookupEnv func(string) (string, bool)
		want      string
		wantErr   bool
	}{
		// Basic evaluation
		{
			name:      "simple variable",
			expr:      "filename",
			vars:      map[string]string{"filename": "alu"},
			lookupEnv: env,
			want:      "alu",
		},
		{
			name:      "variable with digits",
			expr:      "var1",
			vars:      map[string]string{"var1": "ok"},
			lookupEnv: env,
			want:      "ok",
		},
		{
			name:      "env variable",
			expr:      "$USER",
			vars:      map[string]string{},
			lookupEnv: env,
			want:      "julian",
		},
		{
			name:      "env variable with digits",
			expr:      "$USER2",
			vars:      map[string]string{},
			lookupEnv: env,
			want:      "julian2",
		},
		{
			name:      "standalone string literal",
			expr:      `"text"`,
			vars:      map[string]string{},
			lookupEnv: env,
			want:      "text",
		},
		{
			name:      "string literal with surrounding whitespace",
			expr:      `  "hello world"  `,
			vars:      map[string]string{},
			lookupEnv: env,
			want:      "hello world",
		},
		{
			name:      "string literal with escaped quotes",
			expr:      `"say \"hi\""`,
			vars:      map[string]string{},
			lookupEnv: env,
			want:      `say "hi"`,
		},

		// Concatenation (+)
		{
			name:      "concatenation with +",
			expr:      `"tb_" + filename + "_top"`,
			vars:      map[string]string{"filename": "alu"},
			lookupEnv: env,
			want:      "tb_alu_top",
		},

		// Fallback (|)
		{
			name:      "fallback picks var over env and literal",
			expr:      `username | $USER | "bob"`,
			vars:      map[string]string{"username": "alice"},
			lookupEnv: env,
			want:      "alice",
		},
		{
			name:      "fallback uses env when var missing",
			expr:      `username | $USER | "bob"`,
			vars:      map[string]string{},
			lookupEnv: env,
			want:      "julian",
		},
		{
			name:      "fallback uses literal when var and env missing",
			expr:      `username | $MISSING | "bob"`,
			vars:      map[string]string{},
			lookupEnv: env,
			want:      "bob",
		},
		{
			name:      "fallback skips empty env variable",
			expr:      `$EMPTY_ENV | "bob"`,
			vars:      map[string]string{},
			lookupEnv: env,
			want:      "bob",
		},
		{
			name:      "fallback literal containing operator",
			expr:      `missing | "a | b"`,
			vars:      map[string]string{},
			lookupEnv: env,
			want:      "a | b",
		},

		// Conditional AND (&)
		{
			name:      "AND succeeds when both sides resolve",
			expr:      `prefix & "ok"`,
			vars:      map[string]string{"prefix": "yes"},
			lookupEnv: env,
			want:      "ok",
		},
		{
			name:      "AND fails when left side is missing",
			expr:      `missing & "should-not-appear"`,
			vars:      map[string]string{},
			lookupEnv: env,
			want:      `missing & "should-not-appear"`,
		},

		// Safety & edge cases (must never panic!)
		{
			name:      "empty expression does not panic",
			expr:      "",
			vars:      map[string]string{},
			lookupEnv: env,
			want:      "",
		},
		{
			name:      "whitespace-only expression does not panic",
			expr:      "   ",
			vars:      map[string]string{},
			lookupEnv: env,
			want:      "   ",
		},
		{
			name:      "single quote char does not panic",
			expr:      `"`,
			vars:      map[string]string{},
			lookupEnv: env,
			want:      `"`,
		},
		{
			name:      "unclosed quote does not corrupt content",
			expr:      `"unclosed`,
			vars:      map[string]string{},
			lookupEnv: env,
			want:      `"unclosed`,
		},
		{
			name:      "adjacent variables without operator are rejected",
			expr:      "a b",
			vars:      map[string]string{"a": "first", "b": "second"},
			lookupEnv: env,
			want:      "a b",
		},
		{
			name:      "trailing operator is rejected",
			expr:      "a |",
			vars:      map[string]string{"a": "first"},
			lookupEnv: env,
			want:      "a |",
		},
		{
			name:      "leading operator is rejected",
			expr:      "+ a",
			vars:      map[string]string{"a": "first"},
			lookupEnv: env,
			want:      "+ a",
		},
		{
			name:      "SystemVerilog replication fragment does not fail with error",
			expr:      "4{a",
			vars:      map[string]string{"a": "sig"},
			lookupEnv: env,
			want:      "4{a",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			defer func() {
				if r := recover(); r != nil {
					t.Fatalf("Compile(%q) panicked: %v", tc.expr, r)
				}
			}()

			got, err := Compile(tc.expr, mockLookup(tc.vars), tc.lookupEnv)
			if (err != nil) != tc.wantErr {
				t.Fatalf("Compile(%q) error = %v, wantErr %v", tc.expr, err, tc.wantErr)
			}
			if !tc.wantErr && got != tc.want {
				t.Errorf("Compile(%q) = %q, want %q", tc.expr, got, tc.want)
			}
		})
	}
}
