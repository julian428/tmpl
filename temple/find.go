package temple

import (
	"strings"
)

type Temple struct {
	Start   int
	End     int
	Content string
}

func createTemple(s string, start int, end int) (Temple, bool) {
	if start < 0 || end <= start {
		return Temple{}, false
	}

	t := Temple{
		Start:   start,
		End:     end + 2,
		Content: s[start+2 : end],
	}

	return t, true
}

func nextIndex(s string, start int, sep string) int {
	if start >= len(s) {
		return -1
	}

	idx := strings.Index(s[start:], sep)

	if idx == -1 {
		return -1
	}
	return start + idx
}

// find temples {{...}} in a string
func Find(s string) ([]Temple, error) {
	left := nextIndex(s, 0, "{{")
	right := nextIndex(s, 0, "}}")
	var temples []Temple

	for left >= 0 && right >= 0 {
		if right < left {
			right = nextIndex(s, right+2, "}}")
		} else {
			nextLeft := nextIndex(s, left+1, "{{")
			if nextLeft > right || nextLeft == -1 {
				if tmpl, ok := createTemple(s, left, right); ok {
					temples = append(temples, tmpl)
				}
				right = nextIndex(s, right+2, "}}")
			}
			left = nextLeft
		}
	}

	return temples, nil
}
