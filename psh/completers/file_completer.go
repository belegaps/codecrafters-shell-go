package completers

import (
	"os"
	"path/filepath"
	"strings"

	"github.com/chzyer/readline"
	ports "github.com/codecrafters-io/shell-starter-go/ports/driven"
)

func NewFileCompleter(workingDir ports.ForManagingCwd) readline.AutoCompleter {
	return &fileCompleter{
		wd: workingDir,
	}
}

type fileCompleter struct {
	wd ports.ForManagingCwd
}

func (fc *fileCompleter) Do(prefix []rune, pos int) (newLine [][]rune, lcp int) {
	return fc.findFiles(string(prefix[:pos]))
}

func (fc *fileCompleter) findFiles(prefix string) (completions [][]rune, commonPrefix int) {
	path, err := fc.makeAbsolute(prefix)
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
	return completions, len(prefix) + LongestCommonPrefix(completions)
}

func (fc *fileCompleter) makeAbsolute(path string) (absolutePath string, err error) {
	if fc.wd.IsAbs(path) {
		return path, nil
	}

	hasSuffix := path == "" || strings.HasSuffix(path, string(os.PathSeparator))

	cwd, err := fc.wd.GetCwd()
	if err != nil {
		return "", err
	}

	absolutePath = filepath.Join(cwd, path)
	if hasSuffix {
		absolutePath += string(os.PathSeparator)
	}

	return absolutePath, nil
}

var _ readline.AutoCompleter = (*fileCompleter)(nil)
