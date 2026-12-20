package template

import (
	"fmt"
	"io/fs"
	"path/filepath"
	"strings"
)

func extractFileExtension(file string) string {
	if idx := strings.IndexByte(file, '.'); idx != -1 {
		return file[idx:]
	}

	return ""
}

// ParseFilePath returns the parent directory, the filename, the extensions and the filename without the extensions
func ParseFilePath(path string) (string, string, string, string) {
	filePath, _ := filepath.Abs(path)
	fileParent := filepath.Base(filepath.Dir(filePath))
	fileBase := filepath.Base(path)
	fileName, _, _ := strings.Cut(fileBase, ".")
	fileExtensions := extractFileExtension(fileBase)

	if fileName == "" {
		fileName = fileBase
	}

	return fileParent, fileBase, fileName, fileExtensions
}

// Parse returns a map of file/extension -> template path
func Parse(path string) (map[string]string, error) {
	if path == "" {
		return nil, fmt.Errorf("template.Parse empty path was given")
	}

	files := make(map[string]string)
	mapFile := func(filePath string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if filePath == "" {
			return fmt.Errorf("template.Parse.mapFile empty path was given")
		}

		if entry.IsDir() {
			return nil
		}

		_, fileBase, _, _ := ParseFilePath(filePath)
		files[fileBase] = filePath

		return nil
	}

	if err := filepath.WalkDir(path, mapFile); err != nil {
		return nil, err
	}

	return files, nil
}
