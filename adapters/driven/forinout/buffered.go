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

func (b *BufferedIO) Stdin() io.ReadCloser {
	return &closeableBuffer{&b.In}
}

func (b *BufferedIO) Stdout() io.WriteCloser {
	return &closeableBuffer{&b.Out}
}

func (b *BufferedIO) Stderr() io.WriteCloser {
	return &closeableBuffer{&b.Err}
}

func (b *BufferedIO) Close() error {
	return nil
}

var _ driven.ForInputOutput = (*BufferedIO)(nil)

type closeableBuffer struct {
	b *bytes.Buffer
}

func (c *closeableBuffer) Read(p []byte) (n int, err error) {
	return c.b.Read(p)
}

func (c *closeableBuffer) Write(p []byte) (n int, err error) {
	return c.b.Write(p)
}

func (c *closeableBuffer) Close() error {
	return nil
}

var _ io.ReadWriteCloser = (*closeableBuffer)(nil)
