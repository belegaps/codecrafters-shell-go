package builtins

import (
	"os"
	"strings"

	"github.com/chzyer/readline"
	"github.com/codecrafters-io/shell-starter-go/adapters/driven"
	"github.com/codecrafters-io/shell-starter-go/external"
	ports "github.com/codecrafters-io/shell-starter-go/ports/driven"
	"github.com/codecrafters-io/shell-starter-go/psh/completers"
)

var Builtins = map[string]BuiltinFn{}

func Execute(
	inout ports.ForInputOutput,
	env ports.ForReadingEnv,
	history ports.ForKeepingHistory,
	cmd string,
	args []string,
) (external.Process, bool, error) {
	if command, found := Builtins[cmd]; !found {
		return nil, false, os.ErrNotExist
	} else {
		process := newBuiltinProcess(inout, env, history, command, args)
		return process, true, nil
	}
}

type builtinProcess struct {
	errResult error
	builtin   BuiltinFn
	wait      chan chan error
}

func newBuiltinProcess(
	inout ports.ForInputOutput,
	env ports.ForReadingEnv,
	history ports.ForKeepingHistory,
	command BuiltinFn,
	args []string,
) *builtinProcess {
	proc := builtinProcess{
		wait: make(chan chan error),
	}

	done := make(chan error)
	go proc.runCommand(done, inout, env, history, command, args)
	go proc.eventLoop(done)
	return &proc
}

func (b *builtinProcess) Close() error {
	close(b.wait)
	return nil
}

func (b *builtinProcess) Wait() (err error) {
	ch := make(chan error)
	defer func() {
		if reason := recover(); reason != nil {
			err = b.errResult
		}
		close(ch)
	}()
	b.wait <- ch
	err = <-ch
	return err
}

func (b *builtinProcess) runCommand(
	done chan error,
	inout ports.ForInputOutput,
	env ports.ForReadingEnv,
	history ports.ForKeepingHistory,
	command BuiltinFn,
	args []string,
) {
	done <- command(inout, env, history, args)
}

func (b *builtinProcess) eventLoop(done chan error) {
	var waiters []chan error
	var err error
	var exited bool
loop:
	for {
		select {
		case waiter, ok := <-b.wait:
			if !ok {
				break loop
			}
			if exited {
				waiter <- err
			} else {
				waiters = append(waiters, waiter)
			}
		case err = <-done:
			b.errResult = err
			exited = true
			for _, waiter := range waiters {
				waiter <- err
			}
			waiters = nil
		}
	}
	close(done)
}

var _ external.Process = (*builtinProcess)(nil)

func init() {
	Builtins["echo"] = func(inout ports.ForInputOutput, _ ports.ForReadingEnv, _ ports.ForKeepingHistory, args []string) error {
		return Echo(inout, args)
	}

	Builtins["exit"] = func(_ ports.ForInputOutput, _ ports.ForReadingEnv, _ ports.ForKeepingHistory, _ []string) error {
		return Exit()
	}

	Builtins["type"] = func(inout ports.ForInputOutput, env ports.ForReadingEnv, _ ports.ForKeepingHistory, args []string) error {
		return Type(inout, env, args)
	}

	Builtins["pwd"] = func(inout ports.ForInputOutput, _ ports.ForReadingEnv, _ ports.ForKeepingHistory, _ []string) error {
		return Pwd(inout, driven.ForManagingCwdAdapter)
	}

	Builtins["cd"] = func(inout ports.ForInputOutput, _ ports.ForReadingEnv, _ ports.ForKeepingHistory, args []string) error {
		return Cd(inout, driven.ForManagingCwdAdapter, args)
	}

	Builtins["history"] = func(inout ports.ForInputOutput, _ ports.ForReadingEnv, history ports.ForKeepingHistory, args []string) error {
		return History(inout, history, args)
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
	return newLine, pos + completers.LongestCommonPrefix(newLine)
}
