package template

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
)

func ResolveDir(envName string) (string, error) {
	dir := os.Getenv(envName)

	if dir == "" {
		userDir, err := os.UserHomeDir()
		if err != nil {
			return "", err
		}
		dir = filepath.Join(userDir, "Templates")
	}

	return dir, nil
}

func Map(dir string) (map[string]string, error) {
	templates := map[string]string{}

	saveTemplatePath := func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}

		if entry.IsDir() {
			return nil
		}

		fileBase, _, fileExtensions := FileInfo(path)
		templates[fileBase] = path

		if fileExtensions != "" && templates[fileExtensions] == "" {
			templates[fileExtensions] = path
		}

		return nil
	}

	err := filepath.WalkDir(dir, saveTemplatePath)
	if err != nil {
		return nil, err
	}

	return templates, nil
}

func Find(templates map[string]string, filename string) ([]byte, error) {
	if templates == nil || filename == "" {
		return nil, fmt.Errorf("template.Find: invalid arguments")
	}

	fileBase, _, fileExtensions := FileInfo(filename)
	var templatePath string
	if val, ok := templates[fileBase]; ok && fileBase != "" {
		templatePath = val
	} else if val, ok := templates[fileExtensions]; ok && fileExtensions != "" {
		templatePath = val
	} else {
		return nil, nil
	}

	template, err := os.ReadFile(templatePath)
	if err != nil {
		return nil, err
	}

	return template, nil
}
