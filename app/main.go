package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"

	"github.com/chzyer/readline"
	"github.com/codecrafters-io/shell-starter-go/adapters/driven/forinout"
	"github.com/codecrafters-io/shell-starter-go/builtins"
	"github.com/codecrafters-io/shell-starter-go/files"
	"github.com/codecrafters-io/shell-starter-go/input"
	"github.com/codecrafters-io/shell-starter-go/ports/driven"
	"github.com/codecrafters-io/shell-starter-go/psh"
	"github.com/codecrafters-io/shell-starter-go/walk"
)

func main() {
	inout := &forinout.StandardIO{}

	cfg := readline.Config{
		AutoComplete: builtins.AutoCompleter(inout),
		Prompt:       "$ ",
	}

	rl, err := readline.NewEx(&cfg)
	if err != nil {
		panic(err)
	}
	defer mustClose(rl)

	env := environment()

	for {
		fmt.Print("$ ")

		cmd, args, err := input.ReadInput(rl)
		if err == nil {
			err = runCommand(inout, env, cmd, args)
		}

		if err != nil && errors.Is(err, io.EOF) {
			break
		}
	}
}

func mustClose(rl *readline.Instance) {
	err := rl.Close()
	if err != nil {
		panic(err)
	}
}

func runCommand(inout driven.ForInputOutput, env map[string]string, cmd string, args []string) (err error) {
	if inout, args, err = psh.Redirect(inout, args); err != nil {
		return err
	}

	defer func(inout driven.ForInputOutput) {
		err := inout.Close()
		if err != nil {
			_, _ = fmt.Fprintf(os.Stderr, "error closing input: %v\n", err)
		}
	}(inout)

	if command, found := builtins.Builtins[cmd]; found {
		err = command(inout, env, args)
	} else {
		err = execute(inout, env, cmd, args)
	}
	return err
}

func execute(inout driven.ForInputOutput, env map[string]string, cmd string, args []string) error {
	execCmd, err := findCommand(inout, env["PATH"], cmd, args)
	if err != nil {
		return err
	}

	execCmd.Stderr = inout.Stderr()
	execCmd.Stdout = inout.Stdout()
	execCmd.Stdin = inout.Stdin()

	return execCmd.Run()
}

func findCommand(inout driven.ForInputOutput, pathEnv string, arg0 string, args []string) (*exec.Cmd, error) {
	executable, err := walk.SearchPath(pathEnv, files.IsExecutable, arg0)
	if err != nil {
		return nil, err
	}

	if executable == "" {
		_, err = inout.Stderr().Write([]byte(fmt.Sprintf("%s: not found\n", arg0)))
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
