package temple

import (
	"slices"
	"testing"
)

func TestLex(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  []Token
	}{
		{
			name:  "simple variable",
			input: "filename",
			want:  []Token{{Value: "filename", T: TokenVariable}},
		},
		{
			name:  "env variable",
			input: "$USER",
			want:  []Token{{Value: "$USER", T: TokenEnv}},
		},
		{
			name:  "variable and env with digits in name",
			input: "var1 | $USER_2",
			want: []Token{
				{Value: "var1", T: TokenVariable},
				{Value: "|", T: TokenOperator},
				{Value: "$USER_2", T: TokenEnv},
			},
		},
		{
			name:  "operators without spaces",
			input: `filename+"_pkg"`,
			want: []Token{
				{Value: "filename", T: TokenVariable},
				{Value: "+", T: TokenOperator},
				{Value: `"_pkg"`, T: TokenString},
			},
		},
		{
			name:  "fallback chain with string containing spaces",
			input: `username | $USER | "John Doe"`,
			want: []Token{
				{Value: "username", T: TokenVariable},
				{Value: "|", T: TokenOperator},
				{Value: "$USER", T: TokenEnv},
				{Value: "|", T: TokenOperator},
				{Value: `"John Doe"`, T: TokenString},
			},
		},
		{
			name:  "leading and trailing whitespace around quoted string",
			input: `  "hello world"  `,
			want:  []Token{{Value: `"hello world"`, T: TokenString}},
		},
		{
			name:  "multiple spaces and tabs between tokens",
			input: "a  \t |  \t \"bob\"",
			want: []Token{
				{Value: "a", T: TokenVariable},
				{Value: "|", T: TokenOperator},
				{Value: `"bob"`, T: TokenString},
			},
		},
		{
			name:  "quoted string containing operator characters",
			input: `missing | "a | b + c"`,
			want: []Token{
				{Value: "missing", T: TokenVariable},
				{Value: "|", T: TokenOperator},
				{Value: `"a | b + c"`, T: TokenString},
			},
		},
		{
			name:  "quoted string with escaped quotes",
			input: `"say \"hi\""`,
			want:  []Token{{Value: `"say \"hi\""`, T: TokenString}},
		},
		{
			name:  "empty or whitespace-only expression produces no tokens",
			input: "   ",
			want:  nil,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := Lex(tc.input)
			if err != nil {
				t.Fatalf("Lex(%q) unexpected error: %v", tc.input, err)
			}
			if !slices.Equal(got, tc.want) {
				t.Errorf("Lex(%q) =\n  %#v\nwant:\n  %#v", tc.input, got, tc.want)
			}
		})
	}
}
