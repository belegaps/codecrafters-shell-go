package main

import (
	"fmt"
	"os"

	"github.com/codecrafters-io/shell-starter-go/builtins"
	"github.com/codecrafters-io/shell-starter-go/input"
)

func main() {
	for {
		fmt.Print("$ ")

		cmd, args, err := input.ReadInput()
		if err != nil {
			_, _ = os.Stderr.WriteString(err.Error() + "\n")
			os.Exit(1)
		}

		if "exit" == cmd {
			break
		} else if "echo" == cmd {
			err = builtins.Echo(args, os.Stderr.WriteString)
			if err != nil {
				_, _ = os.Stderr.WriteString(err.Error() + "\n")
				os.Exit(1)
			}
		} else {
			_, _ = os.Stderr.WriteString(
				fmt.Sprintf("%s: command not found\n", cmd),
			)
		}
	}
}
