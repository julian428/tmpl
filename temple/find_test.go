package temple

import (
	"slices"
	"testing"
)

func TestFind(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  []Temple
	}{
		{
			name:  "single tag",
			input: "module {{filename}};",
			want:  []Temple{{Start: 7, End: 19, Content: "filename"}},
		},
		{
			name:  "multiple tags",
			input: "{{a}} and {{b}}",
			want: []Temple{
				{Start: 0, End: 5, Content: "a"},
				{Start: 10, End: 15, Content: "b"},
			},
		},
		{
			name:  "no tags",
			input: "plain text only",
			want:  nil,
		},
		{
			name:  "closing braces before opening braces",
			input: "}} before {{ok}}",
			want:  []Temple{{Start: 10, End: 16, Content: "ok"}},
		},
		{
			name:  "triple opening braces around tag",
			input: "{{{filename}}}",
			want:  []Temple{{Start: 1, End: 13, Content: "filename"}},
		},
		{
			name:  "unclosed opening braces before valid tag",
			input: "assign x = {{4{a}, {{filename}}};",
			want:  []Temple{{Start: 19, End: 31, Content: "filename"}},
		},
		{
			name:  "empty braces",
			input: "a {{}} b",
			want:  []Temple{{Start: 2, End: 6, Content: ""}},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := Find(tc.input)
			if err != nil {
				t.Fatalf("Find(%q) unexpected error: %v", tc.input, err)
			}
			if !slices.Equal(got, tc.want) {
				t.Errorf("Find(%q) = %+v, want %+v", tc.input, got, tc.want)
			}
		})
	}
}
