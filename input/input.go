package input

import (
	"bufio"
	"os"
)

func ReadInput() (string, []string, error) {
	input, err := bufio.NewReader(os.Stdin).ReadString('\n')
	if err != nil {
		return "", nil, err
	}

	tk := tokenizer{}
	args, err := tk.tokenize(input)
	if err != nil {
		return "", nil, err
	}

	return args[0], args[1:], nil
}
