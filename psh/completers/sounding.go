package completers

import (
	"github.com/chzyer/readline"
	"github.com/codecrafters-io/shell-starter-go/ports/driven"
)

func SoundingCompleter(
	bellRinger driven.ForRingingTheBell,
	delegate readline.AutoCompleter,
) readline.AutoCompleter {
	return &soundingCompleter{
		bellRinger: bellRinger,
		delegate:   delegate,
	}
}

type soundingCompleter struct {
	bellRinger driven.ForRingingTheBell
	delegate   readline.AutoCompleter
}

func (s *soundingCompleter) Do(line []rune, pos int) (newLine [][]rune, length int) {
	newLine, length = s.delegate.Do(line, pos)
	if len(newLine) == 0 {
		s.bellRinger.YankTheRope()
	}
	return
}
