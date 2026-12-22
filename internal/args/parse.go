package args

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"maps"
	"os"
	"path/filepath"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/julian428/tmpl/internal/config"
	"github.com/julian428/tmpl/template"
)

const (
	environmentPathVariable = "TMPL_DIR"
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

type Args struct {
	Force bool
	List  bool
	Help  bool

	EvalFile   bool
	EvalString string
	EvalPath   bool

	InputPath   string
	OutputPaths []string
	Vars        variables
}

func evaluateInputPath(runtimePath string, configPath string) string {
	if runtimePath != "" {
		return runtimePath
	}

	if environmentPath := os.Getenv(environmentPathVariable); environmentPath != "" {
		return environmentPath
	}

	if configPath != "" {
		return configPath
	}

	if defaultPath, err := os.UserHomeDir(); err == nil {
		return filepath.Join(defaultPath, "Templates")
	}

	return ""
}

func BuildDynamicVars(filePath string, a Args) func(string) (string, bool) {
	fileInfo, err := template.ParseFilePath(filePath)
	if err != nil {
		return func(v string) (string, bool) {
			return "", false
		}
	}
	dynamicVars := map[string]string{
		"grandparent": fileInfo.GrandParent,
		"parent":      fileInfo.Parent,
		"fullname":    fileInfo.Base,
		"filename":    fileInfo.Name,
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

		firstVarRune, _ := utf8.DecodeRuneInString(varname)
		if unicode.IsUpper(firstVarRune) {
			firstValRune, width := utf8.DecodeRuneInString(val)
			return string(unicode.ToUpper(firstValRune)) + val[width:], true
		}

		return "", false
	}
}

func Parse(args []string, stdout, stderr io.Writer) (Args, error) {
	if len(args) == 0 {
		return Args{}, fmt.Errorf("arguments don't exist or are empty")
	}

	flags := flag.NewFlagSet("tmpl", flag.ContinueOnError)

	runtimeInputPath := flags.String("d", "", "Templates directory")
	runtimeConfigPath := flags.String("c", "", "Config file path")
	runtimeForce := flags.Bool("f", false, "Replace file if it exists")
	runtimeList := flags.Bool("l", false, "List available templates")
	evaluateFile := flags.Bool("e", false, "Compile a file and output the result to stdout")
	evaluateString := flags.String("s", "", "Compile a string and output the result to stdout")
	evaluatePath := flags.Bool("p", false, "Match a template to a file")

	runtimeVars := make(variables)
	flags.Var(runtimeVars, "D", "Defines custom variable: -D var=value")

	flags.Usage = func() {
		flags.SetOutput(stdout)
		_, _ = fmt.Fprintf(stdout, "Usage: %s [options] <files>\n\n", flags.Name())
		_, _ = fmt.Fprintln(stdout, "Options: ")
		flags.PrintDefaults()
		flags.SetOutput(stderr)
	}

	flags.SetOutput(stderr)
	if err := flags.Parse(args); err != nil {
		if !errors.Is(err, flag.ErrHelp) {
			return Args{Help: false}, err
		}
		return Args{Help: true}, nil
	}

	var cfg config.Config
	if *runtimeConfigPath == "" {
		newCfg, err := config.Load()
		if err != nil {
			return Args{Help: false}, err
		}
		cfg = newCfg
	} else {
		newCfg, err := config.LoadFromFile(*runtimeConfigPath)
		if err != nil {
			return Args{Help: false}, err
		}
		cfg = newCfg
	}

	if cfg.Variables != nil {
		maps.Copy(cfg.Variables, runtimeVars)
	} else {
		cfg.Variables = runtimeVars
	}

	a := Args{
		Force: *runtimeForce,
		List:  *runtimeList,
		Help:  false,

		EvalFile:   *evaluateFile,
		EvalPath:   *evaluatePath,
		EvalString: *evaluateString,

		InputPath:   evaluateInputPath(*runtimeInputPath, cfg.TemplatesDir),
		OutputPaths: flags.Args(),
		Vars:        cfg.Variables,
	}

	return a, nil
}
