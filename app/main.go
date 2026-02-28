package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"

	"github.com/codecrafters-io/shell-starter-go/adapters/driven/forinout"
	"github.com/codecrafters-io/shell-starter-go/builtins"
	"github.com/codecrafters-io/shell-starter-go/files"
	"github.com/codecrafters-io/shell-starter-go/input"
	"github.com/codecrafters-io/shell-starter-go/ports/driven"
	"github.com/codecrafters-io/shell-starter-go/walk"
)

func main() {
	env := environment()

	for {
		fmt.Print("$ ")

		inout := &forinout.StandardIO{}

		cmd, args, err := input.ReadInput()
		if err == nil {
			if command, found := builtins.Builtins[cmd]; found {
				err = command(inout, env, args)
			} else {
				err = execute(inout, env, cmd, args)
			}
		}

		if err != nil {
			if os.IsNotExist(err) {
				_, _ = inout.Stderr().Write([]byte(fmt.Sprintf("%s: not found\n", cmd)))
			} else if errors.Is(err, io.EOF) {
				break
			} else if !errors.Is(err, builtins.ErrExit) {
				_, _ = inout.Stderr().Write([]byte(err.Error() + "\n"))
				os.Exit(1)
			}
		}
	}
}

func execute(inout driven.ForInputOutput, env map[string]string, cmd string, args []string) error {
	execCmd, err := findCommand(env["PATH"], cmd, args)
	if err != nil {
		return err
	}

	execCmd.Stderr = inout.Stderr()
	execCmd.Stdout = inout.Stdout()
	execCmd.Stdin = inout.Stdin()

	return execCmd.Run()
}

func findCommand(pathEnv string, arg0 string, args []string) (*exec.Cmd, error) {
	executable, err := walk.SearchPath(pathEnv, files.IsExecutable, arg0)
	if err != nil {
		return nil, err
	}

	if executable == "" {
		return nil, os.ErrNotExist
	}

	cmd := exec.Command(executable, args...)
	cmd.Args[0] = arg0

	return cmd, nil
}

func environment() map[string]string {
	env := map[string]string{}
	for _, e := range os.Environ() {
		pair := strings.SplitN(e, "=", 2)
		env[pair[0]] = pair[1]
	}
	return env
}
