package main

import (
	"errors"
	"fmt"
	"io"
	"os"

	"github.com/julian428/tmpl/internal/args"
	"github.com/julian428/tmpl/template"
	"github.com/julian428/tmpl/temple"
)

func writeFile(path string, content []byte, force bool) error {
		fileForceFlag := os.O_EXCL
		if force {
			fileForceFlag = os.O_TRUNC
		}
		fileFlags := os.O_WRONLY | os.O_CREATE | fileForceFlag

		outputFile, err := os.OpenFile(path, fileFlags, 0644)
		if err != nil {
			return err
		}

		// save compiled template to output file
		if _, err := outputFile.Write(content); err != nil {
			_ = outputFile.Close()
			return err
		}

		if err := outputFile.Close(); err != nil {
			return err
		}

		return nil
}

func evaluateFile(inputFilePath string, outputFilePath string, a args.Args) (string, error) {
	if inputFilePath == "" {
		return "", nil
	}

	// read template
	templateContent, err := os.ReadFile(inputFilePath)
	if err != nil {
		return "", err
	}
	templateContentString := string(templateContent)

	// compile template
	tmpls, err := temple.Find(templateContentString)
	if err != nil {
		return "", err
	}

	// dynamic variables
	lookupVar := args.BuildDynamicVars(outputFilePath, a)

	return temple.Render(tmpls, lookupVar, os.LookupEnv, templateContentString)
}

func compile(a args.Args) error {
	if len(a.OutputPaths) == 0 {
		return fmt.Errorf("no file paths given for compilation")
	}

	templates, err := template.Parse(a.InputPath)
	if err != nil {
		return err
	}

	var errs []error
	for _, outputPath := range a.OutputPaths {
		match, err := template.Emit(outputPath, templates)
		if err != nil {
			errs = append(errs, err)
			continue
		}

		//compile template
		compiledTemplateContent, err := evaluateFile(match, outputPath, a)
		if err != nil {
			errs = append(errs, err)
			continue
		}

		// open output file
		if err := writeFile(outputPath, []byte(compiledTemplateContent), a.Force); err != nil {
			errs = append(errs, err)
			continue
		}
	}

	return errors.Join(errs...)
}

func run(runtimeArgs []string, stdout, stderr io.Writer) error {
	a, err := args.Parse(runtimeArgs, stdout, stderr)
	if err != nil {
		return err
	}

	switch {
		case a.Help: return nil

		case a.List:
			templates, err := template.Parse(a.InputPath)
			if err != nil {
				return err
			}

			for key, value := range templates {
				fmt.Fprintf(stdout, "- \033[33m%s\033[0m:\033[32m%s\033[0m\n", key, value)
			}

			return nil

		case a.EvalPath:
			if len(a.OutputPaths) == 0 {
				return fmt.Errorf("no paths given for path evaluation")
			}

			templates, err := template.Parse(a.InputPath)
			if err != nil {
				return err
			}

			for _, outputPath := range a.OutputPaths {
				match, err := template.Emit(outputPath, templates)
				if err != nil {
					return err
				}

				fmt.Fprintf(stdout, "- \033[33m%s\033[0m:\033[32m%s\033[0m\n", outputPath, match)
			}

			return nil

		case a.EvalString != "":
			lookupVar := args.BuildDynamicVars("", a)
			result, err := temple.Compile(a.EvalString, lookupVar, os.LookupEnv)
			if err != nil {
				return err
			}

			fmt.Fprintf(stdout, "%s\n", result)
			return nil

		case a.EvalFile:
			if len(a.OutputPaths) == 0 {
				return fmt.Errorf("no paths given for file evaluation")
			}
			var errs []error
			for _, outputPath := range a.OutputPaths {
				content, err := evaluateFile(outputPath, outputPath, a)
				if err != nil {
					errs = append(errs, err)
					continue
				}

				fmt.Fprintf(stdout, "%s", content)
			}

			return errors.Join(errs...)

		default: return compile(a)
	}
}

func main() {
	runtimeArgs := os.Args
	if len(runtimeArgs) < 2 {
		fmt.Fprintf(os.Stderr, "No arguments were given. Usage: tmpl [options] <files>\n")
		os.Exit(1)
	}

	err := run(runtimeArgs[1:], os.Stdout, os.Stderr)
	if err != nil {
		fmt.Fprintf(os.Stderr, "%v\n", err)
		os.Exit(1)
	}
}
