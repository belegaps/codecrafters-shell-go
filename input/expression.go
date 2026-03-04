package input

import (
	"errors"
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
	Start(inout driven.ForInputOutput, env driven.ForReadingEnv) (external.Process, error)
}

func ParseExpression(inp Reader, terminals []rune) (Expression, error) {
	tkTerminals := append(terminals, ' ', '\t')

	var tokens []Token
	for !slices.Contains(terminals, inp.Current()) {
		tokens = append(tokens, ParseToken(inp, tkTerminals))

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
	closers   []io.Closer
}

func (e *expression) Close() error {
	var errs []error
	for _, closer := range e.closers {
		errs = append(errs, closer.Close())
	}
	return errors.Join(errs...)
}

func (e *expression) Args() []string {
	return e.args
}

func (e *expression) Redirects() []Redirect {
	return e.redirects
}

func (e *expression) Start(inout driven.ForInputOutput, env driven.ForReadingEnv) (external.Process, error) {
	inout, err := e.applyRedirects(inout)
	if err != nil {
		return nil, err
	}

	var process external.Process
	process, err = e.runCommand(inout, env)
	if err != nil {
		return nil, err
	}

	return process, nil
}

func (e *expression) applyRedirects(inout driven.ForInputOutput) (driven.ForInputOutput, error) {
	rio := forinout.RedirectIO{
		In:  inout.Stdin(),
		Out: inout.Stdout(),
		Err: inout.Stderr(),
	}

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
				return nil, err
			}

			e.closers = append(e.closers, writer)
		}

		if redirect.FileDesc() == 1 {
			rio.Out = writer
		} else if redirect.FileDesc() == 2 {
			rio.Err = writer
		}
	}

	return &rio, nil
}

func (e *expression) runCommand(inout driven.ForInputOutput, env driven.ForReadingEnv) (process external.Process, err error) {
	cmd := e.args[0]
	args := e.args[1:]

	process, err = builtins.Execute(inout, env, cmd, args)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return nil, err
	}

	return execute(inout, env, cmd, args)
}

var _ Expression = (*expression)(nil)
