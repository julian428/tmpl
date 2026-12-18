package main

import (
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

import "github.com/julian428/templ/template"
import "github.com/julian428/templ/utils"

func buildVars(targetPath string, now time.Time) map[string]string {
	fullname := filepath.Base(targetPath)
	filename, _, _ := strings.Cut(fullname, ".")

	t := now.Format(time.TimeOnly)
	date := now.Format(time.DateOnly)
	dateTime := now.Format(time.DateTime)

	vars := map[string]string{
		"fullname": fullname,
		"FULLNAME": strings.ToUpper(fullname),
		"filename": filename,
		"FILENAME": strings.ToUpper(filename),
		"time":     t,
		"date":     date,
		"datetime": dateTime,
	}

	return vars
}

func run(args []string) error {
	if args == nil || len(args) == 0 {
		return fmt.Errorf("Arguments don't exist or are empty")
	}

	now := time.Now()

	flags := flag.NewFlagSet("templ", flag.ContinueOnError)
	dir := flags.String("d", "", "Templates directory")
	force := flags.Bool("f", false, "Replace file if it exists")
	list := flags.Bool("l", false, "List available templates")

	flags.Usage = func() {
		w := flags.Output()
		fmt.Fprintf(w, "Usage: %s [options] <files>\n\n", flags.Name())
		fmt.Fprintln(w, "Options: ")
		flags.PrintDefaults()
	}

	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			flags.SetOutput(os.Stdout)
			return nil
		}
		return fmt.Errorf("Unknown flag")
	}

	templatesDir := *dir
	if templatesDir == "" {
		dir, err := template.ResolveDir("TEMPL_DIR")
		if err != nil {
			return err
		}
		templatesDir = dir
	}

	if *list {
		if err := utils.ListDirectory(templatesDir); err != nil {
			return err
		}
	}

	if len(flags.Args()) == 0 {
		return nil
	}

	templates, err := template.Map(templatesDir)
	if err != nil {
		return err
	}

	for _, filename := range flags.Args() {
		templateContent, err := template.Find(templates, filename)
		if err != nil {
			return err
		}

		var vars map[string]string
		var parsedTemplate []byte

		if len(templateContent) > 0 {
			vars = buildVars(filename, now)
			parsedTemplate = template.Render(templateContent, vars)
		}

		if err := template.Create(filename, parsedTemplate, *force); err != nil {
			return err
		}
	}

	return nil
}

func main() {
	args := os.Args
	if len(args) < 2 {
		fmt.Fprintf(os.Stderr, "No arguments were given. Usage: templ [options] <files>\n")
		os.Exit(1)
	}

	err := run(args[1:])
	if err != nil {
		fmt.Fprintf(os.Stderr, "%v\n", err)
		os.Exit(1)
	}
}
