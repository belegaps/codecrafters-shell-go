package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func main() {
	for {
		fmt.Print("$ ")

		cmd, err := readInput()
		if err != nil {
			_, _ = os.Stderr.WriteString(err.Error() + "\n")
			os.Exit(1)
		}

		if strings.Compare(cmd, "exit") == 0 {
			break
		}

		_, _ = os.Stderr.WriteString(fmt.Sprintf("%s: command not found\n", cmd))
	}
}

func readInput() (string, error) {
	cmd, err := bufio.NewReader(os.Stdin).ReadString('\n')
	if err != nil {
		return "", err
	}

	cmd, _ = strings.CutSuffix(cmd, "\n")
	return cmd, nil
}
