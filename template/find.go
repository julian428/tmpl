package template

import (
	"github.com/julian428/templ/utils"
	"os"
	"fmt"
	"path/filepath"
	"io/fs"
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

		fileBase := filepath.Base(path)
		fileExtensions := utils.ExtractExtension(fileBase)
		
		templates[fileBase] = path

		if templates[fileExtensions] == "" {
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
		return nil, fmt.Errorf("templates.Find: Invalid arguments")
	}

	fileBase := filepath.Base(filename)
	fileExtensions := utils.ExtractExtension(fileBase)
var filepath string
	if val, ok := templates[fileBase]; ok {
		filepath = val
	} else if val, ok := templates[fileExtensions]; ok {
		filepath = val
	} else {
		_ = filepath
		return nil, nil
	}

	template, err := os.ReadFile(filepath)
	if err != nil {
		return nil, err
	}
	
	return template, nil
}
