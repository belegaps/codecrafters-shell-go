package completers

import (
	"math"

	"github.com/chzyer/readline"
)

func CombinedCompleter(completers ...readline.AutoCompleter) readline.AutoCompleter {
	return &combined{
		completers: completers,
	}
}

type combined struct {
	completers []readline.AutoCompleter
}

func (c *combined) Do(line []rune, pos int) (newLine [][]rune, length int) {
	if len(c.completers) == 0 {
		return nil, 0
	}

	suffixes := map[string]bool{}
	longestCommonPrefix := math.MaxInt

	for _, completer := range c.completers {
		nl, lcp := completer.Do(line, pos)
		if len(nl) == 0 {
			continue
		}

		for _, l := range nl {
			suffixes[string(l)] = true
		}

		if lcp < longestCommonPrefix {
			longestCommonPrefix = lcp
		}
	}

	for suffix, found := range suffixes {
		if !found {
			continue
		}
		newLine = append(newLine, []rune(suffix))
	}

	return newLine, longestCommonPrefix
}

var _ readline.AutoCompleter = (*combined)(nil)
