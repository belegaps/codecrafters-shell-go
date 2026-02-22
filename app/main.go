package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

type PrintFn func(string) (int, error)

func main() {
	for {
		fmt.Print("$ ")

		cmd, args, err := readInput()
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

func readInput() (string, []string, error) {
	input, err := bufio.NewReader(os.Stdin).ReadString('\n')
	if err != nil {
		return "", nil, err
	}

	cmd, args := splitInput(input)
	return cmd, args, nil
}

func splitInput(input string) (string, []string) {
	input, _ = strings.CutSuffix(input, "\n")

	cmds := strings.Split(input, " ")

	return cmds[0], cmds[1:]
}

func echo(args []string, print PrintFn) error {
	_, err := print(fmt.Sprintf("%s\n", strings.Join(args, " ")))
	return err
}
