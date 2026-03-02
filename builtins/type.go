package builtins

import (
	"fmt"

	"github.com/codecrafters-io/shell-starter-go/files"
	"github.com/codecrafters-io/shell-starter-go/ports/driven"
	"github.com/codecrafters-io/shell-starter-go/walk"
)

func Type(inout driven.ForInputOutput, env driven.ForReadingEnv, args []string) error {
	if len(args) == 0 {
		return IllegalArgumentError
	}

	for _, arg := range args {
		err := checkType(inout, env, arg)
		if err != nil {
			return err
		}
	}

	return nil
}

func checkType(inout driven.ForInputOutput, env driven.ForReadingEnv, arg string) error {
	stdout := func(s string) error {
		_, err := inout.Stdout().Write([]byte(s))
		return err
	}
	stderr := func(s string) error {
		_, err := inout.Stderr().Write([]byte(s))
		return err
	}

	var err error
	if _, found := Builtins[arg]; found {
		return stdout(fmt.Sprintf("%s is a shell builtin\n", arg))
	}

	pathEnv := env.GetEnv("PATH")
	if pathEnv == "" {
		return nil
	}

	executable, err := walk.SearchPath(pathEnv, files.IsExecutable, arg)
	if err != nil {
		return err
	}

	if executable != "" {
		return stdout(fmt.Sprintf("%s is %s\n", arg, executable))
	}

	return stderr(fmt.Sprintf("%s: not found\n", arg))
}
