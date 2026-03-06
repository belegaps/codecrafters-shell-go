package input

import (
	"io"
	"os"
	"slices"

	"github.com/codecrafters-io/shell-starter-go/adapters/driven/forinout"
	"github.com/codecrafters-io/shell-starter-go/builtins"
	"github.com/codecrafters-io/shell-starter-go/external"
	"github.com/codecrafters-io/shell-starter-go/ports/driven"
)

type Expression interface {
	io.Closer

	Args() []string
	Redirects() []Redirect
	Start(inout driven.ForInputOutput, env driven.ForReadingEnv, history driven.ForKeepingHistory) (external.Process, error)
}

func ParseExpression(inp Reader, terminals []rune) (Expression, error) {
	var tokens []Token
	for !slices.Contains(terminals, inp.Current()) {
		tokens = append(tokens, ParseToken(inp, terminals))

		inp.SkipWhitespace()

		if slices.Contains(terminals, inp.Current()) {
			break
		}
	}

	e := expression{}
	for _, t := range tokens {
		switch t.Type() {
		case ArgumentToken:
			e.args = append(e.args, t.Contents())
		case RedirectToken:
			e.redirects = append(e.redirects, t.(Redirect))
		}
	}
	return &e, nil
}

type expression struct {
	args      []string
	redirects []Redirect
}

func (e *expression) Close() error {
	return nil
}

func (e *expression) Args() []string {
	return e.args
}

func (e *expression) Redirects() []Redirect {
	return e.redirects
}

func (e *expression) Start(
	inout driven.ForInputOutput,
	env driven.ForReadingEnv,
	history driven.ForKeepingHistory,
) (external.Process, error) {
	inout, closers, err := e.applyRedirects(inout)
	if err != nil {
		closeAll(closers)
		return nil, err
	}

	var process external.Process
	process, err = e.runCommand(inout, env, history)
	if err != nil {
		closeAll(closers)
		return nil, err
	}

	go func(w external.Waiter, closers []io.Closer) {
		_ = w.Wait()
		closeAll(closers)
	}(process, closers)

	return process, nil
}

func (e *expression) applyRedirects(inout driven.ForInputOutput) (driven.ForInputOutput, []io.Closer, error) {
	rio := forinout.RedirectIO{
		In:  inout.Stdin(),
		Out: inout.Stdout(),
		Err: inout.Stderr(),
	}

	var closers []io.Closer

	for _, redirect := range e.redirects {
		var writer io.WriteCloser
		var err error

		permissions := os.O_CREATE | os.O_WRONLY
		if redirect.Mode() == ">>" {
			permissions |= os.O_APPEND
		}

		target := redirect.Target()
		if target != "" {
			writer, err = os.OpenFile(target, permissions, 0644)
			if err != nil {
				return nil, closers, err
			}

			closers = append(closers, writer)
		}

		if redirect.FileDesc() == 1 {
			rio.Out = writer
		} else if redirect.FileDesc() == 2 {
			rio.Err = writer
		}
	}

	return &rio, closers, nil
}

func (e *expression) runCommand(
	inout driven.ForInputOutput,
	env driven.ForReadingEnv,
	history driven.ForKeepingHistory,
) (process external.Process, err error) {
	cmd := e.args[0]
	args := e.args[1:]

	var found bool
	if process, found, err = builtins.Execute(inout, env, history, cmd, args); found {
		return process, err
	}

	return execute(inout, env, cmd, args)
}

var _ Expression = (*expression)(nil)

func closeAll(closers []io.Closer) {
	for _, closer := range closers {
		_ = closer.Close()
	}
}
