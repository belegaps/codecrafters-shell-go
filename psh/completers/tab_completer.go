package completers

import (
	"os"
	"sort"
	"strings"

	"github.com/chzyer/readline"
	"github.com/codecrafters-io/shell-starter-go/ports/driven"
)

// RefreshFn redraws the input line when called
type RefreshFn func()

func TabCompleter(
	completer readline.AutoCompleter,
	workingDir driven.ForManagingCwd,
	refresh RefreshFn,
) readline.Listener {
	return &tabCompleter{
		delegate:   completer,
		workingDir: workingDir,
		refresh:    refresh,
	}
}

type tabCompleter struct {
	delegate   readline.AutoCompleter
	workingDir driven.ForManagingCwd
	refresh    RefreshFn
}

func (t *tabCompleter) OnChange(line []rune, pos int, key rune) (newLine []rune, newPos int, ok bool) {
	if key != readline.CharTab {
		return line, pos, false
	}

	suffixes, common := t.delegate.Do(line, pos)
	if len(suffixes) == 0 {
		return line, pos, false
	}

	if len(suffixes) == 1 {
		newLine = make([]rune, 0, len(line)+len(suffixes[0]))
		newLine = append(newLine, line[:pos]...)
		newLine = append(newLine, suffixes[0]...)
		newLine = append(newLine, line[pos:]...)
		return newLine, pos + len(suffixes[0]), true
	}

	common -= pos
	if common > 0 {
		newLine = make([]rune, 0, len(line)+common)
		newLine = append(newLine, line[:pos]...)
		newLine = append(newLine, suffixes[0][:common]...)
		newLine = append(newLine, line[pos:]...)
		return newLine, pos + len(suffixes[0]), true
	}

	options := make([]string, 0, len(suffixes))
	for _, suffix := range suffixes {
		options = append(options, string(line[:pos])+string(suffix))
	}
	sort.Strings(options)

	_, _ = os.Stdout.Write([]byte("\n"))
	_, _ = os.Stdout.Write([]byte(strings.Join(options, " ")))
	_, _ = os.Stdout.Write([]byte("\n"))
	t.refresh()

	return line, pos + common, true
}
