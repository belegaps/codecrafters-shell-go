package main

import (
	"errors"
	"fmt"
	"io"
	"os"

	"github.com/codecrafters-io/shell-starter-go/builtins"
	"github.com/codecrafters-io/shell-starter-go/input"
)

func main() {
	for {
		fmt.Print("$ ")

		cmd, args, err := input.ReadInput()
		if err == nil {
			if command, found := builtins.Builtins[cmd]; found {
				err = command(args, os.Stderr.WriteString)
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
