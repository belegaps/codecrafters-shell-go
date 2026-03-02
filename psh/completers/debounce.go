package completers

import (
	"slices"

	"github.com/chzyer/readline"
)

func DebounceCompleter(delegate readline.AutoCompleter) readline.AutoCompleter {
	return &debounceCompleter{
		delegate: delegate,
	}
}

type debounceCompleter struct {
	delegate readline.AutoCompleter
	last     struct {
		line []rune
		pos  int
	}
}

func (d *debounceCompleter) Do(line []rune, pos int) (newLine [][]rune, length int) {
	newLine, length = d.delegate.Do(line, pos)
	if len(newLine) > 1 {
		if d.matchLast(line, pos) {
			return
		}

		newLine = nil
		length = 0
	}

	d.last.line = line
	d.last.pos = pos
	return
}

func (d *debounceCompleter) matchLast(line []rune, pos int) bool {
	if pos != d.last.pos {
		return false
	}

	if len(line) != len(d.last.line) {
		return false
	}

	return slices.Compare(line, d.last.line) == 0
}
