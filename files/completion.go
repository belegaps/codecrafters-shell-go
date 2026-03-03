package files

import (
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/chzyer/readline"
	ports "github.com/codecrafters-io/shell-starter-go/ports/driven"
	"github.com/codecrafters-io/shell-starter-go/psh/completers"
)

func AutoCompleter(env ports.ForReadingEnv) readline.AutoCompleter {
	return &pathCompleter{
		env: env,
	}
}

type pathCompleter struct {
	env ports.ForReadingEnv
}

func (pc *pathCompleter) Do(line []rune, pos int) (newLine [][]rune, lcp int) {
	prefix := string(line[:pos])

	commands := findCommands(pc.env.GetEnv("PATH"))

	for _, command := range commands {
		if strings.HasPrefix(command, prefix) {
			newLine = append(newLine, append([]rune(command)[pos:], ' '))
		}
	}

	lcp = pos + completers.LongestCommonPrefix(newLine)
	return newLine, lcp
}

func findCommands(pathEnv string) []string {
	paths := strings.Split(pathEnv, string(os.PathListSeparator))

	commandSet := map[string]bool{}
	for _, dir := range paths {
		entries, err := os.ReadDir(dir)
		if err != nil {
			continue
		}

		for _, entry := range entries {
			stat, err := os.Stat(filepath.Join(dir, entry.Name()))
			if err != nil {
				continue
			}

			if !isExecutable(stat.Mode()) {
				continue
			}

			if stat.IsDir() {
				continue
			}

			commandSet[entry.Name()] = true
		}
	}

	commands := make([]string, 0, len(commandSet))
	for command := range commandSet {
		commands = append(commands, command)
	}
	sort.Strings(commands)

	return commands
}

func isExecutable(fm os.FileMode) bool {
	return (fm & 0111) != 0
}
