package builtins

import (
	"errors"
	"fmt"
	"os"
	"path"
	"strings"
)

func Type(env map[string]string, args []string, print PrintFn) error {
	if len(args) == 0 {
		return IllegalArgumentError
	}

	for _, arg := range args {
		err := checkType(env, arg, print)
		if err != nil {
			return err
		}
	}

	return nil
}

func checkType(env map[string]string, arg string, print PrintFn) error {
	var err error
	if _, found := Builtins[arg]; found {
		_, err = print(fmt.Sprintf("%s is a shell builtin\n", arg))
	} else {
		found, err = checkExternal(env, arg, print)
		if err == nil && !found {
			_, err = print(fmt.Sprintf("%s: not found\n", arg))
		}
	}
	return err
}

func checkExternal(env map[string]string, command string, print PrintFn) (found bool, err error) {
	var pathEnv string

	if pathEnv, found = env["PATH"]; !found {
		return false, nil
	}

	return forEachPathSegment(pathEnv, func(pathSegment string) (bool, error) {
		return checkExecutable(command, path.Join(pathSegment, command), print)
	})
}

func checkExecutable(arg string, cmd string, print PrintFn) (found bool, err error) {
	var executable bool
	if executable, err = isExecutable(cmd); err != nil {
		return false, err
	}

	if !executable {
		return false, nil
	}

	_, err = print(fmt.Sprintf("%s is %s\n", arg, cmd))
	return true, err
}

func forEachPathSegment(path string, fn func(pathSegment string) (cont bool, err error)) (found bool, err error) {
	for _, segment := range strings.Split(path, ":") {
		found, err = fn(segment)
		if err != nil {
			return false, err
		}

		if found {
			return true, nil
		}
	}

	return false, nil
}

func isExecutable(cmd string) (bool, error) {
	stat, err := os.Stat(cmd)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return false, nil
		}

		return false, err
	}

	if stat.Mode().Perm()&0111 == 0 {
		return false, nil
	}

	return true, nil
}
