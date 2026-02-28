package forinout

import (
	"io"
	"os"

	"github.com/codecrafters-io/shell-starter-go/ports/driven"
)

type StandardIO struct{}

func (s StandardIO) Stdin() io.Reader {
	return os.Stdin
}

func (s StandardIO) Stdout() io.Writer {
	return os.Stdout
}

func (s StandardIO) Stderr() io.Writer {
	return os.Stderr
}

func (s StandardIO) Close() error {
	return nil
}

var _ driven.ForInputOutput = (*StandardIO)(nil)
