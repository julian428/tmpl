package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"maps"
	"os"
	"strings"
	"time"

	"github.com/julian428/tmpl/template"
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

func listDirectory(path string, stdout io.Writer) error {
	if path == "" {
		return nil
	}

	dirContents, err := os.ReadDir(path)
	if err != nil {
		return err
	}

	for _, entry := range dirContents {
		if entry.IsDir() {
			fmt.Fprintln(stdout, "\033[34m"+entry.Name()+"\033[0m")
		} else {
			fmt.Fprintln(stdout, entry.Name())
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

func run(args []string, stdout, stderr io.Writer) error {
	if len(args) == 0 {
		return fmt.Errorf("arguments don't exist or are empty")
	}

	now := time.Now()

	flags := flag.NewFlagSet("tmpl", flag.ContinueOnError)
	dir := flags.String("d", "", "Templates directory")
	force := flags.Bool("f", false, "Replace file if it exists")
	list := flags.Bool("l", false, "List available templates")
	userVars := make(variables)
	flags.Var(userVars, "D", "Defines custom variable: -D var=value")

	flags.Usage = func() {
		flags.SetOutput(stdout)
		fmt.Fprintf(stdout, "Usage: %s [options] <files>\n\n", flags.Name())
		fmt.Fprintln(stdout, "Options: ")
		flags.PrintDefaults()
		flags.SetOutput(stderr)
	}

	flags.SetOutput(stderr)
	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return nil
		}
		return err
	}

	templatesDir := *dir
	if templatesDir == "" {
		dir, err := template.ResolveDir("TMPL_DIR")
		if err != nil {
			return err
		}
		templatesDir = dir
	}

	if *list {
		if err := listDirectory(templatesDir, stdout); err != nil {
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

	var errs []error
	for _, filename := range flags.Args() {
		templateContent, err := template.Find(templates, filename)
		if err != nil {
			errs = append(errs, err)
			continue
		}

		var parsedTemplate []byte

		if len(templateContent) > 0 {
			fileVars := buildVars(filename, now)
			maps.Copy(fileVars, userVars)
			parsedTemplate = template.Render(templateContent, fileVars, os.LookupEnv)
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
		fmt.Fprintf(os.Stderr, "No arguments were given. Usage: tmpl [options] <files>\n")
		os.Exit(1)
	}

	err := run(args[1:], os.Stdout, os.Stderr)
	if err != nil {
		fmt.Fprintf(os.Stderr, "%v\n", err)
		os.Exit(1)
	}
}
