package forinout

import (
	"bytes"
	"io"

	"github.com/codecrafters-io/shell-starter-go/ports/driven"
)

type BufferedIO struct {
	In  bytes.Buffer
	Out bytes.Buffer
	Err bytes.Buffer
}

func (b *BufferedIO) Stdin() io.Reader {
	return &b.In
}

func (b *BufferedIO) Stdout() io.Writer {
	return &b.Out
}

func (b *BufferedIO) Stderr() io.Writer {
	return &b.Err
}

func (b *BufferedIO) Close() error {
	return nil
}

var _ driven.ForInputOutput = (*BufferedIO)(nil)
