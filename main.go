package main

import (
	"fmt"
	"os"
	"time"
	"strings"
	"path/filepath"
)

import "github.com/julian428/templ/template"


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

func run(args []string) error {
  if args == nil || len(args) == 0 {
    return fmt.Errorf("Arguments don't exist or are empty")
  }

  now := time.Now()

	templatesDir, err := template.ResolveDir("TEMPL_DIR")
	if err != nil {
		return err
	}
  
	filename := args[0]
	templateContent, err := template.Find(templatesDir, filename)
	if err != nil {
		return err
	}

  var vars map[string]string
  var parsedTemplate []byte
  if len(templateContent) > 0 {
    vars = buildVars(filename, now)
	  parsedTemplate = template.Render(templateContent, vars)
	}

	return template.Create(filename, parsedTemplate)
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
