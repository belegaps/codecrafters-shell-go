package files

import (
	"errors"
	"os"
)

func IsExecutable(cmd string) (bool, error) {
	stat, err := os.Stat(cmd)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return false, nil
		}

		return false, err
	}

	if stat.IsDir() {
		return false, nil
	}

	if stat.Mode().Perm()&0111 == 0 {
		return false, nil
	}

	return true, nil
}
