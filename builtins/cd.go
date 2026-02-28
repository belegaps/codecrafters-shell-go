package builtins

import (
	"fmt"
	"os"
	"strings"

	"github.com/codecrafters-io/shell-starter-go/ports/driven"
)

func Cd(inout driven.ForInputOutput, workingDir driven.ForManagingCwd, args []string) error {
	stderr := func(value string) (int, error) {
		return inout.Stderr().Write([]byte(value))
	}

	path, err := resolve(workingDir, args[0])
	if err != nil {
		return err
	}

	if dir, err := workingDir.IsDir(path); !dir {
		_, _ = stderr(fmt.Sprintf("cd: %s: No such file or directory\n", path))
		return os.ErrNotExist
	} else if err != nil {
		return err
	}

	return workingDir.ChangeDir(path)
}

func resolve(workingDir driven.ForManagingCwd, path string) (string, error) {
	if workingDir.IsAbs(path) {
		return path, nil
	}

	pathParts := strings.Split(path, string(os.PathSeparator))
	if len(pathParts) == 0 {
		return "", nil
	}

	if pathParts[0] == "~" {
		home, err := workingDir.GetHomeDir()
		if err != nil {
			return "", err
		}

		homeParts := strings.Split(home, string(os.PathSeparator))

		pathParts = append(homeParts, pathParts[1:]...)
		return strings.Join(pathParts, string(os.PathSeparator)), nil
	}

	cwd, err := workingDir.GetCwd()
	if err != nil {
		return "", err
	}

	cwdParts := strings.Split(cwd, string(os.PathSeparator))

	for len(pathParts) > 0 {
		part := pathParts[0]
		pathParts = pathParts[1:]

		if part == "." {
			continue
		}

		if part == ".." {
			if len(cwdParts) == 0 {
				return "", os.ErrNotExist
			}
			cwdParts = cwdParts[:len(cwdParts)-1]
		} else {
			cwdParts = append(cwdParts, part)
		}
	}

	return strings.Join(cwdParts, string(os.PathSeparator)), nil
}
