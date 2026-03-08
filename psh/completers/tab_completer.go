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

func NewTabCompleter(
	commandCompleter readline.AutoCompleter,
	fileCompleter readline.AutoCompleter,
	workingDir driven.ForManagingCwd,
	refresh RefreshFn,
) readline.Listener {
	return &tabCompleter{
		cmdCompleter:  commandCompleter,
		fileCompleter: fileCompleter,
		workingDir:    workingDir,
		refresh:       refresh,
	}
}

type tabCompleter struct {
	cmdCompleter  readline.AutoCompleter
	fileCompleter readline.AutoCompleter
	workingDir    driven.ForManagingCwd
	refresh       RefreshFn
}

func (t *tabCompleter) OnChange(line []rune, pos int, key rune) (newLine []rune, newPos int, ok bool) {
	if key != readline.CharTab {
		return line, pos, false
	}

	prefix, _, isCommand := findPrefix(line, pos)

	var (
		suffixes [][]rune
		common   int
	)

	if isCommand {
		suffixes, common = t.cmdCompleter.Do(line, pos)
	} else {
		suffixes, common = t.fileCompleter.Do(prefix, len(prefix))
	}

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

	common -= len(prefix)
	if common > 0 {
		newLine = make([]rune, 0, len(line)+common)
		newLine = append(newLine, line[:pos]...)
		newLine = append(newLine, suffixes[0][:common]...)
		newLine = append(newLine, line[pos:]...)
		return newLine, pos + len(suffixes[0]), true
	}

	options := make([]string, 0, len(suffixes))
	for _, suffix := range suffixes {
		options = append(options, string(prefix)+string(suffix))
	}
	sort.Strings(options)

	_, _ = os.Stdout.Write([]byte("\n"))
	_, _ = os.Stdout.Write([]byte(strings.Join(options, " ")))
	_, _ = os.Stdout.Write([]byte("\n"))
	t.refresh()

	return line, pos + common, true
}

func findPrefix(line []rune, pos int) (prefix []rune, startPos int, isCommand bool) {
	state := 0
	startPos = 0
	isCommand = true

	for _, ch := range line[:pos] {
		switch state {
		case 0: // Initial whitespace
			if ch == ' ' || ch == '\t' {
				continue
			}
			startPos = pos
			prefix = []rune{ch}
			state = 1

		case 1: // command
			if ch == ' ' || ch == '\t' {
				isCommand = false
				prefix = []rune{}
				state = 2
				continue
			}
			prefix = append(prefix, ch)

		case 2: // inter-arg whitespace
			if ch == ' ' || ch == '\t' {
				continue
			}
			startPos = pos
			prefix = []rune{ch}
			state = 3

		case 3: // argument
			if ch == ' ' || ch == '\t' {
				prefix = []rune{}
				state = 2
				continue
			}
			prefix = append(prefix, ch)
		}
	}
	return prefix, startPos, isCommand
}
