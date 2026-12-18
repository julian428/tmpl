package template

import "os"

func Create(targetPath string, content []byte, force bool) error {
	createFlag := os.O_EXCL
	if force {
		createFlag = os.O_TRUNC
	}

	file, err := os.OpenFile(targetPath, os.O_WRONLY|os.O_CREATE|createFlag, 0644)
	if err != nil {
		return err
	}

	if _, err := file.Write(content); err != nil {
		_ = file.Close()
		return err
	}

	return file.Close()
}
