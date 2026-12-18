package utils

import "strings"

func ExtractExtension(file string) string {
	if idx := strings.IndexByte(file, '.'); idx != -1 {
		return file[idx:]
	}

	return ""
}

