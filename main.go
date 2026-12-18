package main

import (
	"errors"
	"flag"
	"fmt"
	"os"
	"strings"
	"time"
	"maps"

	"github.com/julian428/templ/template"
)

type variables map[string]string

func (vars variables) String() string {
	return fmt.Sprintf("%v", map[string]string(vars))
}

func (vars variables) Set(value string) error {
	key, val, ok := strings.Cut(value, "=")
	if !ok || key == "" {
		return fmt.Errorf("expected format: key=value, got: %q", value)
	}
	vars[key] = val
	return nil
}

func listDirectory(path string) error {
	dirContents, err := os.ReadDir(path)
	if err != nil {
		return err
	}

	for _, entry := range dirContents {
		if entry.IsDir() {
			fmt.Fprintln(os.Stdout, "\033[34m"+entry.Name()+"\033[0m")
		} else {
			fmt.Fprintln(os.Stdout, entry.Name())
		}
	}

	return nil
}

func buildVars(targetPath string, now time.Time) variables {
	fullname, filename, _ := template.FileInfo(targetPath)

	t := now.Format(time.TimeOnly)
	date := now.Format(time.DateOnly)
	dateTime := now.Format(time.DateTime)

	vars := make(variables)
	vars["fullname"] = fullname
	vars["FULLNAME"] = strings.ToUpper(fullname)
	vars["filename"] = filename
	vars["FILENAME"] = strings.ToUpper(filename)
	vars["time"] = t
	vars["date"] = date
	vars["datetime"] = dateTime

	return vars
}

func run(args []string) error {
	if len(args) == 0 {
		return fmt.Errorf("arguments don't exist or are empty")
	}

	now := time.Now()

	flags := flag.NewFlagSet("templ", flag.ContinueOnError)
	dir := flags.String("d", "", "Templates directory")
	force := flags.Bool("f", false, "Replace file if it exists")
	list := flags.Bool("l", false, "List available templates")
	userVars := make(variables)
	flags.Var(userVars, "D", "Defines custom variable: -D var=value")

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
		return err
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
		if err := listDirectory(templatesDir); err != nil {
			return err
		}
		return nil
	}

	if len(flags.Args()) == 0 {
		return fmt.Errorf("no files were given")
	}

	templates, err := template.Map(templatesDir)
	if err != nil {
		return err
	}

	errs := make([]error, len(flags.Args()))

	for _, filename := range flags.Args() {
		templateContent, err := template.Find(templates, filename)
		if err != nil {
			errs = append(errs, err)
			continue
		}

		var parsedTemplate []byte

		if len(templateContent) > 0 {
			buildVars := buildVars(filename, now)
			maps.Copy(buildVars, userVars)
			parsedTemplate = template.Render(templateContent, buildVars)
		}

		if err := template.Create(filename, parsedTemplate, *force); err != nil {
			errs = append(errs, err)
			continue
		}
	}

	return errors.Join(errs...)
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
