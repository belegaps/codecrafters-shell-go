package input

import (
	"errors"
	"io"
	"os"

	"github.com/codecrafters-io/shell-starter-go/adapters/driven/forinout"
	process2 "github.com/codecrafters-io/shell-starter-go/external"
	"github.com/codecrafters-io/shell-starter-go/ports/driven"
)

type Pipeline interface {
	Expressions() []Expression
	Execute(inout driven.ForInputOutput, env driven.ForReadingEnv) error
}

func ParsePipeline(inp Reader, terminals []rune) (Pipeline, error) {
	exTerminal := append(terminals, '|')

	pl := pipeline{}

	exp, err := ParseExpression(inp, exTerminal)
	if err != nil {
		return nil, err
	}

	pl.exprs = append(pl.exprs, exp)

	for '|' == inp.Current() {
		_ = inp.Next()
		inp.SkipWhitespace()

		exp, err = ParseExpression(inp, exTerminal)
		if err != nil {
			return nil, err
		}

		pl.exprs = append(pl.exprs, exp)
	}

	return &pl, nil
}

type pipeline struct {
	exprs []Expression
}

func (p *pipeline) Execute(inout driven.ForInputOutput, env driven.ForReadingEnv) error {
	var stderr = inout.Stderr()
	var nextIn = inout.Stdin()
	var lastOut = inout.Stdout()
	var waiter *pipelineWaiter

	for i, expr := range p.exprs {
		var err error
		waiter = &pipelineWaiter{
			prev: waiter,
		}

		exprInout := forinout.RedirectIO{
			In:  nextIn,
			Err: stderr,
		}

		if i+1 >= len(p.exprs) {
			exprInout.Out = lastOut
		} else {
			reader, writer, err := os.Pipe()
			if err != nil {
				return err
			}

			waiter.closers = append(waiter.closers, reader, writer)

			nextIn = reader
			exprInout.Out = writer
		}

		waiter.process, err = expr.Start(&exprInout, env)
		if err != nil {
			return err
		}
	}

	if waiter != nil {
		err := waiter.Wait()
		if err != nil {
			return err
		}

		err = waiter.Close()
		if err != nil {
			return err
		}
	}

	return nil
}

type pipelineWaiter struct {
	process2.Waiter
	process process2.Process
	prev    *pipelineWaiter
	closers []io.Closer
}

func (w *pipelineWaiter) Close() error {
	errs := []error{w.process.Close()}
	for _, closer := range w.closers {
		errs = append(errs, closer.Close())
	}
	return errors.Join(errs...)
}

func (w *pipelineWaiter) Wait() error {
	err := w.process.Wait()
	if err != nil {
		return err
	}

	if w.prev == nil {
		return nil
	}

	return w.prev.Wait()
}

var _ process2.Waiter = (*pipelineWaiter)(nil)
var _ io.Closer = (*pipelineWaiter)(nil)

func (p *pipeline) Expressions() []Expression {
	return p.exprs
}

var _ Pipeline = (*pipeline)(nil)
