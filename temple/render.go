package temple

import (
	"strings"
)

func Render(tmpls []Temple, lookupVar LookupFunc, lookupEnv LookupFunc, content string) (string, error) {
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
