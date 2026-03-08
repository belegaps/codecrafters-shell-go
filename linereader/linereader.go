package linereader

import (
	"io"

	"github.com/chzyer/readline"
	"github.com/codecrafters-io/shell-starter-go/builtins"
	"github.com/codecrafters-io/shell-starter-go/files"
	"github.com/codecrafters-io/shell-starter-go/ports/driven"
	"github.com/codecrafters-io/shell-starter-go/psh/completers"
)

func NewLineReader(
	env driven.ForReadingEnv,
	workingDir driven.ForManagingCwd,
	bellRinger driven.ForRingingTheBell,
) (*Instance, error) {
	rl, err := readline.NewEx(&readline.Config{
		AutoComplete: noopCompleter(),
		Prompt:       "$ ",
	})
	if err != nil {
		return nil, err
	}

	commandCompleter := completers.SoundingCompleter(
		bellRinger,
		completers.DebounceCompleter(
			completers.CombinedCompleter(
				builtins.AutoCompleter(),
				files.AutoCompleter(env))))

	fileCompleter := completers.SoundingCompleter(
		bellRinger,
		completers.DebounceCompleter(completers.NewFileCompleter(
			workingDir)))

	rl.Config.Listener = completers.NewTabCompleter(
		commandCompleter, fileCompleter, workingDir, func() { rl.Refresh() })

	return &Instance{
		rl: rl,
	}, nil
}

type Instance struct {
	rl *readline.Instance
}

func (lr *Instance) Close() error {
	return lr.rl.Close()
}

func (lr *Instance) Readline() (string, error) {
	return lr.rl.Readline()
}

func (lr *Instance) AddHistory(line string) error {
	return lr.rl.SaveHistory(line)
}

var _ io.Closer = (*Instance)(nil)

func noopCompleter() *readline.PrefixCompleter {
	return readline.PcItemDynamic(func(_ string) []string {
		return nil
	})
}
