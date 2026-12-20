package temple

import (
	"strings"
)

// Render finds and evaluates all {{...}} expressions in content
func Render(content string, lookupVar LookupFunc, lookupEnv LookupFunc) (string, error) {
	tmpls, err := Find(content)
	if err != nil {
		return "", err
	}

	var compiledTemplateContent strings.Builder
	compiledTemplateContent.Grow(len(content))
	lastTempleIndex := 0

	for _, tmpl := range tmpls {
		result, err := Compile(tmpl.Content, lookupVar, lookupEnv)
		if err != nil {
			return "", err
		}

		compiledTemplateContent.WriteString(content[lastTempleIndex:tmpl.Start])
		compiledTemplateContent.WriteString(result)
		lastTempleIndex = tmpl.End
	}

	compiledTemplateContent.WriteString(content[lastTempleIndex:])
	return compiledTemplateContent.String(), nil
}
