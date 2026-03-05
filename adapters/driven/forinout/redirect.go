package forinout

import (
	"errors"
	"io"

	"github.com/codecrafters-io/shell-starter-go/ports/driven"
)

type RedirectIO struct {
	First bool
	Last  bool
	In    io.ReadCloser
	Out   io.WriteCloser
	Err   io.WriteCloser
}

func (r *RedirectIO) Stdin() io.ReadCloser {
	return r.In
}

func (r *RedirectIO) Stdout() io.WriteCloser {
	return r.Out
}

func (r *RedirectIO) Stderr() io.WriteCloser {
	return r.Err
}

func (r *RedirectIO) Close() error {
	var errs []error
	if !r.First {
		errs = append(errs, r.In.Close())
	}
	if !r.Last {
		errs = append(errs, r.Out.Close())
	}
	return errors.Join(errs...)
}

var _ driven.ForInputOutput = (*RedirectIO)(nil)
