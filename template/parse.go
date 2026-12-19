package template

import (
	"strconv"
	"strings"
	"unicode"
)

type span struct {
	left  int
	right int
}

type spans []span

func correctVarName(s string) bool {
	if s == "" {
		return false
	}

	for i, r := range s {
		if i == 0 {
			if !unicode.IsLetter(r) && r != '_' {
				return false
			}
		} else {
			if !unicode.IsLetter(r) && !unicode.IsDigit(r) && r != '_' {
				return false
			}
		}
	}

	return true
}

func (p span) eval(s string, vars map[string]string, lookupEnv func(string) (string, bool)) (string, bool) {
	if len(s) == 0 {
		return "", false
	}

	// evaluation here the simple one for now
	expr := strings.Split(s[p.left+2:p.right-2], "||")

	parseString := func(str string) (string, bool) {
		if strings.HasPrefix(str, "\"") && strings.HasSuffix(str, "\"") {
			if val, err := strconv.Unquote(str); err == nil {
				return val, true
			}
		}

		return "", false
	}

	parseEnv := func(str string) (string, bool) {
		if !strings.HasPrefix(str, "$") {
			return "", false
		}

		if !correctVarName(str[1:]) {
			return "", false
		}

		return str[1:], true
	}

	var retVal string
	changedRetVal := false

	for _, e := range expr {
		e = strings.TrimSpace(e)
		if val, ok := parseString(e); ok {
			if !changedRetVal {
				changedRetVal = true
				retVal = val
			}
		} else if val, ok := parseEnv(e); ok {
			if lookupEnv == nil {
				continue
			}
			if val, ok := lookupEnv(val); ok && val != "" && !changedRetVal {
				changedRetVal = true
				retVal = val
			}
		} else if correctVarName(e) {
			if val, ok := vars[e]; ok && val != "" && !changedRetVal {
				changedRetVal = true
				retVal = val
			}
		} else {
			return "", false
		}
	}

	return retVal, changedRetVal
}

func (ps *spans) add(left int, right int) {
	if left < 0 || right <= left {
		return
	}

	p := span{
		left:  left,
		right: right + 2,
	}

	*ps = append(*ps, p)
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

func nextQuote(s string, start int) int {
	if start < 0 {
		return -1
	}

	for i := start; i < len(s); i++ {
		if s[i] == '\\' {
			i++
			continue
		}
		if s[i] == '"' {
			return i
		}
	}
	return -1
}

func parse(s string) spans {
	left := nextIndex(s, 0, "{{")
	right := nextIndex(s, 0, "}}")
	var ps spans

	for left >= 0 && right >= 0 {
		if right < left {
			right = nextIndex(s, right+2, "}}")
		} else {
			nextLeft := nextIndex(s, left+1, "{{")
			if nextLeft > right || nextLeft == -1 {
				ps.add(left, right)
				right = nextIndex(s, right+2, "}}")
			}
			left = nextLeft
		}
	}

	return ps
}

func Render(tmpl []byte, vars map[string]string, lookupEnv func(string) (string, bool)) []byte {
	s := string(tmpl)
	ps := parse(s)

	var out strings.Builder
	out.Grow(len(tmpl))
	lastIndex := 0

	for _, p := range ps {
		if val, ok := p.eval(s, vars, lookupEnv); ok {
			out.WriteString(s[lastIndex:p.left])
			out.WriteString(val)
			lastIndex = p.right
		}
	}
	out.WriteString(s[lastIndex:])

	return []byte(out.String())
}
