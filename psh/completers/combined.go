package completers

import "github.com/chzyer/readline"

func CombinedCompleter(completers ...readline.AutoCompleter) readline.AutoCompleter {
	return &combined{
		completers: completers,
	}
}

type combined struct {
	completers []readline.AutoCompleter
}

func (c *combined) Do(line []rune, pos int) (newLine [][]rune, length int) {
	for _, completer := range c.completers {
		nl, _ := completer.Do(line, pos)
		newLine = append(newLine, nl...)
	}
	return newLine, pos
}

var _ readline.AutoCompleter = (*combined)(nil)
