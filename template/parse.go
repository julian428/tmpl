package template

import (
	"fmt"
	"io/fs"
	"path/filepath"
	"strings"
)

// FileInfo holds file information: absolute path, Parent directory, Grand parent directory, base name, name and the extension
type FileInfo struct {
	AbsPath     string // The absolute file path
	Parent      string // The parent directory
	GrandParent string // the parent of the parent directory

	Base      string // the path base so for /etc/nixos/flake.nix -> flake.nix
	Name      string // flake.nix -> flake
	Extension string // flake.nix -> .nix; module.tb.sv -> .tb.sv
}

// ParseFilePath returns the FileInfo structure
func ParseFilePath(path string) (FileInfo, error) {
	filePath, err := filepath.Abs(path)
	if err != nil {
		return FileInfo{}, err
	}

	parentDir := filepath.Dir(filePath)
	dirParent := filepath.Base(filepath.Dir(parentDir))
	fileParent := filepath.Base(parentDir)
	fileBase := filepath.Base(path)
	fileName, fileExtension, _ := strings.Cut(fileBase, ".")

	if fileName == "" {
		fileName = fileBase
	}

	if fileExtension != "" {
		fileExtension = "." + fileExtension
	}

	return FileInfo{
		AbsPath:     filePath,
		Parent:      fileParent,
		GrandParent: dirParent,
		Base:        fileBase,
		Name:        fileName,
		Extension:   fileExtension,
	}, nil
}

// Parse returns a map of file/extension -> template path
func Parse(path string) (map[string]string, error) {
	if path == "" {
		return nil, fmt.Errorf("template.Parse empty path was given")
	}

	files := make(map[string]string)
	mapFile := func(filePath string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if filePath == "" {
			return fmt.Errorf("template.Parse.mapFile empty path was given")
		}

		if entry.IsDir() {
			return nil
		}

		fileInfo, err := ParseFilePath(filePath)
		if err != nil {
			return err
		}
		files[fileInfo.Base] = fileInfo.AbsPath

		return nil
	}

	if err := filepath.WalkDir(path, mapFile); err != nil {
		return nil, err
	}

	return files, nil
}
