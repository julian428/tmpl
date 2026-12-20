package config

import (
	"encoding/json"
	"path/filepath"
	"strings"
	"errors"
	"maps"
	"io"
	"os"

	"fmt"
)

const (
	configEnv = "TMPL_CONFIG"
)

type Config struct {
	TemplatesDir string            `json:"templates_dir,omitempty"`
	//AlwaysForce  bool              `json:"always_force"`
	Variables    map[string]string `json:"variables,omitempty"`
}

func expandHome(path string) (string, error) {
	if path == "~" {
		return os.UserHomeDir()
	}

	if strings.HasPrefix(path, "~/") || strings.HasPrefix(path, "~\\") {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", err
		}
		return filepath.Join(home, path[2:]), nil
	}

	return path, nil
}

func resolvePaths() ([]string, error) {
	paths := make([]string, 0, 3)

	if val, ok := os.LookupEnv(configEnv); ok {
		paths = append(paths, val)
	}
	
	userConfigDir, err := os.UserConfigDir()
	if err != nil {
		return nil, err
	}
	userConfigPath := filepath.Join(userConfigDir, "tmpl", "tmpl.json")
	
	return append(paths, userConfigPath, "/etc/tmpl/tmpl.json"), nil
}

func Read(file io.Reader) (Config, error) {
	dec := json.NewDecoder(file)
	dec.DisallowUnknownFields()

	cfg := Config{Variables: make(map[string]string)}
	if err := dec.Decode(&cfg); err != nil {
		return Config{}, fmt.Errorf("config.Read decode error: %w", err)
	}

	if cfg.TemplatesDir != "" && strings.HasPrefix(cfg.TemplatesDir, "~") {
		newDir, err := expandHome(cfg.TemplatesDir)
		if err != nil {
			return Config{}, err
		}
		cfg.TemplatesDir = newDir
	}

	return cfg, nil
}

func LoadFromFile(path string) (Config, error) {
	file, err := os.Open(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return Config{}, nil
		}
		return Config{}, fmt.Errorf("config.LoadFromFile %s: %w", path, err)
	}
	
	cfg, err := Read(file)
	if err != nil {
		_ = file.Close()
		return Config{}, fmt.Errorf("config.LoadFromFile error while reading %s: %w", path, err)
	}

	return cfg, file.Close()
}

func LoadFromFiles(paths []string) (Config, error) {
	var errs []error
	mainCfg := Config{Variables: make(map[string]string)}
	
	for _, path := range paths {
		cfg, err := LoadFromFile(path)
		errs = append(errs, err)
		
		mainCfg.TemplatesDir = cfg.TemplatesDir
		maps.Copy(mainCfg.Variables, cfg.Variables)
	}

	return mainCfg, errors.Join(errs...)
}

func Load() (Config, error) {
	paths, err := resolvePaths()
	if err != nil {
		return Config{}, err
	}

	return LoadFromFiles(paths)
}
