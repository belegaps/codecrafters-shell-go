package forinout

import (
	"errors"
	"io"

	"github.com/codecrafters-io/shell-starter-go/ports/driven"
)

func NewRedirectIO(base driven.ForInputOutput) *RedirectIO {
	inout := &RedirectIO{
		In:   base.Stdin(),
		Out:  base.Stdout(),
		Err:  base.Stderr(),
		base: base,
	}
	return inout
}

type RedirectIO struct {
	In        io.Reader
	Out       io.Writer
	Err       io.Writer
	base      driven.ForInputOutput
	closables []io.Closer
}

func (r *RedirectIO) Stdin() io.Reader {
	return r.In
}

func (r *RedirectIO) Stdout() io.Writer {
	return r.Out
}

func (r *RedirectIO) Stderr() io.Writer {
	return r.Err
}

func (r *RedirectIO) RedirectOutTo(closer io.WriteCloser) {
	r.Out = closer
	r.closables = append(r.closables, closer)
}

func (r *RedirectIO) RedirectErrTo(closer io.WriteCloser) {
	r.Err = closer
	r.closables = append(r.closables, closer)
}

func (r *RedirectIO) Close() error {
	var errs []error
	for _, c := range r.closables {
		err := c.Close()
		if err != nil {
			errs = append(errs, err)
		}
	}

	if err := r.base.Close(); err != nil {
		errs = append(errs, err)
	}

	return errors.Join(errs...)
}

var _ driven.ForInputOutput = (*RedirectIO)(nil)
