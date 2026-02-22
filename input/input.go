package input

import (
	"bufio"
	"os"
	"strings"
)

func ReadInput() (string, []string, error) {
	input, err := bufio.NewReader(os.Stdin).ReadString('\n')
	if err != nil {
		return "", nil, err
	}

	cmd, args := SplitInput(input)
	return cmd, args, nil
}

func SplitInput(input string) (string, []string) {
	input = strings.TrimRight(input, "\n")
	cmds := strings.Split(input, " ")
	return cmds[0], cmds[1:]
}
