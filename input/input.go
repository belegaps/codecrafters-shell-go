package input

import (
	"github.com/codecrafters-io/shell-starter-go/linereader"
)

func ReadInput(lr *linereader.Instance) (string, []string, error) {
	input, err := lr.Readline()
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
