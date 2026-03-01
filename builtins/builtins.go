package builtins

import (
	"strings"

	"github.com/chzyer/readline"
	"github.com/codecrafters-io/shell-starter-go/adapters/driven"
	driven2 "github.com/codecrafters-io/shell-starter-go/ports/driven"
)

var Builtins = map[string]BuiltinFn{}

func init() {
	Builtins["echo"] = func(inout driven2.ForInputOutput, env map[string]string, args []string) error {
		return Echo(inout, args)
	}

	Builtins["exit"] = func(inout driven2.ForInputOutput, env map[string]string, args []string) error {
		return Exit()
	}

	Builtins["type"] = func(inout driven2.ForInputOutput, env map[string]string, args []string) error {
		return Type(inout, env, args)
	}

	Builtins["pwd"] = func(inout driven2.ForInputOutput, env map[string]string, args []string) error {
		return Pwd(inout, driven.ForManagingCwdAdapter)
	}

	Builtins["cd"] = func(inout driven2.ForInputOutput, env map[string]string, args []string) error {
		return Cd(inout, driven.ForManagingCwdAdapter, args)
	}
}

func AutoCompleter() readline.AutoCompleter {
	return &autoCompleter{
		Builtins,
	}
}

type autoCompleter struct {
	commands map[string]BuiltinFn
}

func (ac *autoCompleter) Do(line []rune, pos int) (newLine [][]rune, length int) {
	for name := range ac.commands {
		if strings.HasPrefix(name, string(line[:pos])) {
			newLine = append(newLine, append([]rune(name)[pos:], ' '))
		}
	}
	return newLine, pos
}
