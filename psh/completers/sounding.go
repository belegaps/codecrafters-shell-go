package completers

import (
	"github.com/chzyer/readline"
	"github.com/codecrafters-io/shell-starter-go/ports/driven"
)

func SoundingCompleter(inout driven.ForInputOutput, delegate readline.AutoCompleter) readline.AutoCompleter {
	return &soundingCompleter{
		inout:    inout,
		delegate: delegate,
	}
}

type soundingCompleter struct {
	inout    driven.ForInputOutput
	delegate readline.AutoCompleter
}

func (s *soundingCompleter) Do(line []rune, pos int) (newLine [][]rune, length int) {
	newLine, length = s.delegate.Do(line, pos)
	if len(newLine) == 0 {
		_, _ = s.inout.Stdout().Write([]byte{0x07})
	}
	return
}
