package template

import (
  "strings"
)

func Render(template []byte, vars map[string]string) []byte {
  pairs := make([]string, 0, len(vars) * 2)
  for key, value := range vars {
    pairs = append(pairs, "{{" + key + "}}", value)
  }

  replacer := strings.NewReplacer(pairs...)
  return []byte(replacer.Replace(string(template)))
}

