package input

import (
	"github.com/chzyer/readline"
)

func ReadInput(rl *readline.Instance) (string, []string, error) {
	input, err := rl.Readline()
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
