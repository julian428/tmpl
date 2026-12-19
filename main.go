package main

import (
	"errors"
	"fmt"
	"io"
	"maps"
	"os"
	"strings"

	"github.com/julian428/tmpl/internal/args"
	"github.com/julian428/tmpl/template"
	"github.com/julian428/tmpl/temple"
)

func buildDynamicVars(filePath string, a args.Args) func(string) (string, bool) {
	outputParent, outputFullName, outputName, _ := template.ParseFilePath(filePath)
	dynamicVars := map[string]string{
		"parent":   outputParent,
		"fullname": outputFullName,
		"filename": outputName,
	}

	maps.Copy(dynamicVars, a.Vars)
	return func(varname string) (string, bool) {
		if varname == "" || dynamicVars == nil {
			return "", false
		}

		if val, ok := dynamicVars[varname]; ok {
			return val, true
		}

		val, ok := dynamicVars[strings.ToLower(varname)]
		if !ok || val == "" {
			return "", ok
		}

		if varname == strings.ToUpper(varname) && varname != strings.ToLower(varname) {
			return strings.ToUpper(val), true
		}

		if string(varname[0]) == strings.ToUpper(string(varname[0])) {
			return strings.ToUpper(string(val[0])) + val[1:], true
		}

		return "", false
	}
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
	lookupVar := buildDynamicVars(outputFilePath, a)

	var compiledTemplateContent strings.Builder
	compiledTemplateContent.Grow(len(templateContentString))
	lastTempleIndex := 0

	for _, tmpl := range tmpls {
		result, err := temple.Compile(tmpl.Content, lookupVar, os.LookupEnv)
		if err != nil {
			return "", err
		}

		compiledTemplateContent.WriteString(templateContentString[lastTempleIndex:tmpl.Start])
		compiledTemplateContent.WriteString(result)
		lastTempleIndex = tmpl.End
	}

	compiledTemplateContent.WriteString(templateContentString[lastTempleIndex:])
	return compiledTemplateContent.String(), nil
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
		fileForceFlag := os.O_EXCL
		if a.Force {
			fileForceFlag = os.O_TRUNC
		}
		fileFlags := os.O_WRONLY | os.O_CREATE | fileForceFlag

		outputFile, err := os.OpenFile(outputPath, fileFlags, 0644)
		if err != nil {
			errs = append(errs, err)
			continue
		}

		// save compiled template to output file
		if _, err := outputFile.Write([]byte(compiledTemplateContent)); err != nil {
			_ = outputFile.Close()
			errs = append(errs, err)
			continue
		}

		if err := outputFile.Close(); err != nil {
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

	if a.Help {
		return nil
	} else if a.List {
		templates, err := template.Parse(a.InputPath)
		if err != nil {
			return err
		}

		for key, value := range templates {
			fmt.Fprintf(stdout, "- \033[33m%s\033[0m:\033[32m%s\033[0m\n", key, value)
		}

		return nil
	} else if a.EvalPath {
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
	} else if a.EvalString != "" {
		lookupVar := buildDynamicVars("", a)
		result, err := temple.Compile(a.EvalString, lookupVar, os.LookupEnv)
		if err != nil {
			return err
		}

		fmt.Fprintf(stdout, "%s\n", result)
		return nil
	} else if a.EvalFile {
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
	} else {
		return compile(a)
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
