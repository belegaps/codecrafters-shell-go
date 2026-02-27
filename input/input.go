package input

import (
	"bufio"
	"io"
	"os"
	"unicode"
)

func ReadInput() (string, []string, error) {
	input, err := bufio.NewReader(os.Stdin).ReadString('\n')
	if err != nil {
		return "", nil, err
	}

	args, err := SplitInput(input)
	if err != nil {
		return "", nil, err
	}

	return args[0], args[1:], nil
}

func SplitInput(input string) ([]string, error) {
	var args []string
	state := 0

	var arg string
	for _, r := range input {
		switch state {
		case 0:
			if r == '\'' {
				state = 1
			} else if unicode.IsSpace(r) {
				continue
			} else {
				arg += string(r)
				state = 2
			}
			break

		case 1:
			if r == '\'' {
				state = 2
			} else {
				arg += string(r)
			}
			break

		case 2:
			if unicode.IsSpace(r) {
				args = append(args, arg)
				arg = ""
				state = 0
			} else if r == '\'' {
				state = 1
			} else {
				arg += string(r)
			}
			break
		}
	}

	if state == 1 {
		return nil, io.EOF
	}

	if arg != "" {
		args = append(args, arg)
	}

	return args, nil
}
