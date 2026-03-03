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
		prefix []rune
		pos    int
	}
}

func (d *debounceCompleter) Do(line []rune, pos int) (newLine [][]rune, lcp int) {
	newLine, lcp = d.delegate.Do(line, pos)
	if len(newLine) > 1 {
		// Return longest common prefix if larger than current position
		if lcp > pos {
			newLine = [][]rune{newLine[0][:lcp-pos]}
			d.last.prefix = slices.Concat(line[:pos], newLine[0])
			d.last.pos = len(d.last.prefix)
			return
		}

		// Return options if second completion
		if d.matchLast(line, pos) {
			return
		}

		// Else debounce completion
		newLine = nil
		lcp = 0
	}

	d.last.prefix = line[:pos]
	d.last.pos = pos
	return
}

func (d *debounceCompleter) matchLast(line []rune, pos int) bool {
	if pos != d.last.pos {
		return false
	}

	if len(line) != len(d.last.prefix) {
		return false
	}

	return slices.Compare(line, d.last.prefix) == 0
}
