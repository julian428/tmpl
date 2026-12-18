package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

func extractExtension(file string) string {
	if idx := strings.IndexByte(file, '.'); idx != -1 {
		return file[idx:]
	}

	return ""
}

func buildVars(targetPath string, now time.Time) map[string]string {
  fullname := filepath.Base(targetPath)
  filename, _, _ := strings.Cut(fullname, ".")

  t := now.Format(time.TimeOnly)
  date := now.Format(time.DateOnly)
  dateTime := now.Format(time.DateTime)

  vars := map[string]string {
    "fullname": fullname,
    "FULLNAME": strings.ToUpper(fullname),
    "filename": filename,
    "FILENAME": strings.ToUpper(filename),
    "time": t,
    "date": date,
    "datetime": dateTime,
  }

  return vars
}

func resolveTemplatesDir() (string, error) {
	templatesDir := os.Getenv("TEMPL_DIR")

	if templatesDir == "" {
		userDir, err := os.UserHomeDir()
		if err != nil {
			return "", err
		}
		templatesDir = filepath.Join(userDir, "Templates")
	}

	return templatesDir, nil
}

func findTemplate(templatesDir string, filename string) ([]byte, error) {
	dirContents, err := os.ReadDir(templatesDir)
	if err != nil {
		return nil, err
	}

	template := ""
	templateFallback := ""
	fileBase := filepath.Base(filename)
	filenameExtensions := extractExtension(fileBase)

	for _, dirEntry := range dirContents {
		if dirEntry.IsDir() {
			continue
		}
		
		entry := dirEntry.Name()
		entryExtensions := extractExtension(entry)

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
		templateContents, err = os.ReadFile(filepath.Join(templatesDir, template))
		if err != nil {
			return nil, err
		}
	}

	return templateContents, nil
}

func renderTemplate(template []byte, vars map[string]string) []byte {
  pairs := make([]string, 0, len(vars) * 2)
  for key, value := range vars {
    pairs = append(pairs, "{{" + key + "}}", value)
  }

  replacer := strings.NewReplacer(pairs...)
  return []byte(replacer.Replace(string(template)))
}

func createFile(targetPath string, content []byte) error {
	file, err := os.OpenFile(targetPath, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0644)
	if err != nil {
		return err
	}

	if _, err := file.Write(content); err != nil {
		_ = file.Close()
		return err
	}

	return file.Close()
}

func run(args []string) error {
  if args == nil || len(args) == 0 {
    return fmt.Errorf("Arguments don't exist or are empty")
  }

  now := time.Now()

	templatesDir, err := resolveTemplatesDir()
	if err != nil {
		return err
	}
  
	filename := args[0]
	template, err := findTemplate(templatesDir, filename)
	if err != nil {
		return err
	}

  var vars map[string]string
  var parsedTemplate []byte
  if len(template) > 0 {
    vars = buildVars(filename, now)
	  parsedTemplate = renderTemplate(template, vars)
	}

	return createFile(filename, parsedTemplate)
}

func main() {
	args := os.Args
	if len(args) < 2 {
		fmt.Fprintf(os.Stderr, "No arguments were given. Usage: templ <filename>\n")
		os.Exit(1)
	}

	err := run(args[1:])
	if err != nil {
		fmt.Fprintf(os.Stderr, "%v\n", err)
		os.Exit(1)
	}
}
