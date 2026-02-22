package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/codecrafters-io/shell-starter-go/builtins"
	"github.com/codecrafters-io/shell-starter-go/input"
)

func main() {
	env := environment()

	for {
		fmt.Print("$ ")

		cmd, args, err := input.ReadInput()
		if err == nil {
			if command, found := builtins.Builtins[cmd]; found {
				err = command(env, args, os.Stderr.WriteString)
			} else {
				_, err = os.Stderr.WriteString(
					fmt.Sprintf("%s: command not found\n", cmd),
				)
			}
		}

		if err != nil {
			if errors.Is(err, io.EOF) {
				break
			} else {
				_, _ = os.Stderr.WriteString(err.Error() + "\n")
				os.Exit(1)
			}
		}
	}
}

func environment() map[string]string {
	env := map[string]string{}
	for _, e := range os.Environ() {
		pair := strings.SplitN(e, "=", 2)
		env[pair[0]] = pair[1]
	}
	return env
}
