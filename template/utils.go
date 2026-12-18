package template

import (
	"path/filepath"
	"strings"
)

func ExtractExtension(file string) string {
	if idx := strings.IndexByte(file, '.'); idx != -1 {
		return file[idx:]
	}

	return ""
}

func FileInfo(path string) (string, string, string) {
	fileBase := filepath.Base(path)
	fileName, _, _ := strings.Cut(fileBase, ".")
	fileExtensions := ExtractExtension(fileBase)

	if fileName == "" {
		fileName = fileBase
	}

	return fileBase, fileName, fileExtensions
}
