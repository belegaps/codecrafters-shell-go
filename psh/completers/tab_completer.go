package completers

import (
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/chzyer/readline"
	"github.com/codecrafters-io/shell-starter-go/ports/driven"
)

// RefreshFn redraws the input line when called
type RefreshFn func()

func NewTabCompleter(
	completer readline.AutoCompleter,
	workingDir driven.ForManagingCwd,
	bellRinger driven.ForRingingTheBell,
	refresh RefreshFn,
) readline.Listener {
	return &tabCompleter{
		delegate:   completer,
		workingDir: workingDir,
		bellRinger: bellRinger,
		refresh:    refresh,
	}
}

type tabCompleter struct {
	delegate   readline.AutoCompleter
	workingDir driven.ForManagingCwd
	bellRinger driven.ForRingingTheBell
	refresh    RefreshFn
}

func (t *tabCompleter) OnChange(line []rune, pos int, key rune) (newLine []rune, newPos int, ok bool) {
	if key != readline.CharTab {
		return line, pos, false
	}

	prefix, isCommand := findPrefix(line, pos)

	var (
		suffixes [][]rune
		common   int
	)

	if isCommand {
		suffixes, common = t.delegate.Do(line, pos)
	} else {
		suffixes, common = t.findFiles(string(prefix))
		if len(suffixes) == 0 {
			t.bellRinger.YankTheRope()
		}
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

func (t *tabCompleter) findFiles(prefix string) (completions [][]rune, commonPrefix int) {
	path, err := t.makeAbsolute(prefix)
	if err != nil {
		return nil, 0
	}

	var (
		baseName string
		dirName  string
	)
	if strings.HasSuffix(path, string(os.PathSeparator)) {
		baseName = ""
		dirName = path
	} else {
		baseName = filepath.Base(path)
		dirName = filepath.Dir(path)
	}

	dirEntries, err := os.ReadDir(dirName)
	if err != nil {
		return nil, 0
	}

	for _, de := range dirEntries {
		if !strings.HasPrefix(de.Name(), baseName) {
			continue
		}

		if de.IsDir() {
			completions = append(completions, []rune(strings.TrimPrefix(de.Name(), baseName)+string(os.PathSeparator)))
		} else {
			completions = append(completions, []rune(strings.TrimPrefix(de.Name(), baseName)+" "))
		}
	}
	return completions, LongestCommonPrefix(completions)
}

func (t *tabCompleter) makeAbsolute(path string) (absolutePath string, err error) {
	if t.workingDir.IsAbs(path) {
		return path, nil
	}

	hasSuffix := path == "" || strings.HasSuffix(path, string(os.PathSeparator))

	cwd, err := t.workingDir.GetCwd()
	if err != nil {
		return "", err
	}

	absolutePath = filepath.Join(cwd, path)
	if hasSuffix {
		absolutePath += string(os.PathSeparator)
	}

	return absolutePath, nil
}

func findPrefix(line []rune, pos int) (prefix []rune, isCommand bool) {
	state := 0
	isCommand = true

	for _, ch := range line[:pos] {
		switch state {
		case 0: // Initial whitespace
			if ch == ' ' || ch == '\t' {
				continue
			}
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
	return prefix, isCommand
}
