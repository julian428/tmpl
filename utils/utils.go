package utils

import (
	"strings"
	"os"
	"fmt"
)

func ExtractExtension(file string) string {
	if idx := strings.IndexByte(file, '.'); idx != -1 {
		return file[idx:]
	}

	return ""
}

func ListDirectory(path string) error {
	dirContents, err := os.ReadDir(path)
	if err != nil {
		return err
	}

	for _, entry := range dirContents {
		if entry.IsDir() {
			fmt.Fprintln(os.Stdout, "\033[34m" + entry.Name() + "\033[0m")
		} else {
			fmt.Fprintln(os.Stdout, entry.Name())
		}
	}

	return nil
}