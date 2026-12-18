package template

import "os"

func Create(targetPath string, content []byte, force bool) error {
	O_PROTECT := os.O_EXCL
	if force {
		O_PROTECT = os.O_TRUNC
	}

	file, err := os.OpenFile(targetPath, os.O_WRONLY|os.O_CREATE|O_PROTECT, 0644)
	if err != nil {
		return err
	}

	if _, err := file.Write(content); err != nil {
		_ = file.Close()
		return err
	}

	return file.Close()
}
