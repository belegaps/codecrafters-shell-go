package main

import (
	"fmt"
	"os"
	"strings"

	"github.com/codecrafters-io/shell-starter-go/input"
)

type PrintFn func(string) (int, error)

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
			err = echo(args, os.Stderr.WriteString)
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

func echo(args []string, print PrintFn) error {
	_, err := print(fmt.Sprintf("%s\n", strings.Join(args, " ")))
	return err
}
