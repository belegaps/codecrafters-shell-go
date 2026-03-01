package builtins

import (
	"strings"

	"github.com/chzyer/readline"
	"github.com/codecrafters-io/shell-starter-go/adapters/driven"
	ports "github.com/codecrafters-io/shell-starter-go/ports/driven"
)

var Builtins = map[string]BuiltinFn{}

func init() {
	Builtins["echo"] = func(inout ports.ForInputOutput, env map[string]string, args []string) error {
		return Echo(inout, args)
	}

	Builtins["exit"] = func(inout ports.ForInputOutput, env map[string]string, args []string) error {
		return Exit()
	}

	Builtins["type"] = func(inout ports.ForInputOutput, env map[string]string, args []string) error {
		return Type(inout, env, args)
	}

	Builtins["pwd"] = func(inout ports.ForInputOutput, env map[string]string, args []string) error {
		return Pwd(inout, driven.ForManagingCwdAdapter)
	}

	Builtins["cd"] = func(inout ports.ForInputOutput, env map[string]string, args []string) error {
		return Cd(inout, driven.ForManagingCwdAdapter, args)
	}
}

func AutoCompleter(inout ports.ForInputOutput) readline.AutoCompleter {
	return &autoCompleter{
		Builtins,
		inout,
	}
}

type autoCompleter struct {
	commands map[string]BuiltinFn
	inout    ports.ForInputOutput
}

func (ac *autoCompleter) Do(line []rune, pos int) (newLine [][]rune, length int) {
	for name := range ac.commands {
		if strings.HasPrefix(name, string(line[:pos])) {
			newLine = append(newLine, append([]rune(name)[pos:], ' '))
		}
	}
	if len(newLine) == 0 {
		_, _ = ac.inout.Stdout().Write([]byte{7})
	}
	return newLine, pos
}
