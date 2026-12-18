package template

import (
  "os"
  "path/filepath"
  "github.com/julian428/templ/utils"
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

func Find(dir string, filename string) ([]byte, error) {
	dirContents, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}

	template := ""
	templateFallback := ""
	fileBase := filepath.Base(filename)
	filenameExtensions := utils.ExtractExtension(fileBase)

	for _, dirEntry := range dirContents {
		if dirEntry.IsDir() {
			continue
		}
		
		entry := dirEntry.Name()
		entryExtensions := utils.ExtractExtension(entry)

		if fileBase == entry {
			template = entry
			break
		} else if filenameExtensions != "" && templateFallback == "" && filenameExtensions == entryExtensions {
			templateFallback = entry
		}
	}

	if template == "" {
	  template = templateFallback
	}

	var templateContents []byte
	if template != "" {
		templateContents, err = os.ReadFile(filepath.Join(dir, template))
		if err != nil {
			return nil, err
		}
	}
	
	return templateContents, nil
}

