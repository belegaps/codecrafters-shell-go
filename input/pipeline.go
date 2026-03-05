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
		waiter = &pipelineWaiter{
			prev: waiter,
		}

		exprInout := forinout.RedirectIO{
			First: i == 0,
			Last:  i+1 == len(p.exprs),
			In:    nextIn,
			Err:   stderr,
		}

		var err error
		if exprInout.Last {
			exprInout.Out = lastOut
		} else {
			nextIn, exprInout.Out, err = os.Pipe()
			if err != nil {
				return err
			}
		}

		waiter.process, err = expr.Start(&exprInout, env)
		if err != nil {
			return err
		}

		go mustWaitAndClose(waiter.process, &exprInout)
	}

	if waiter != nil {
		return waitAndClose(waiter, waiter)
	}

	return nil
}

func waitAndClose(w process2.Waiter, c io.Closer) error {
	err := w.Wait()
	if err == nil {
		err = c.Close()
	}
	return err
}

func mustWaitAndClose(w process2.Waiter, c io.Closer) {
	err := waitAndClose(w, c)
	if err != nil {
		panic(err)
	}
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

func (w *pipelineWaiter) Wait() (err error) {
	err = w.process.Wait()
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
