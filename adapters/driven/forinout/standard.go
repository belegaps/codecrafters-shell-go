package forinout

import (
	"io"
	"os"

	"github.com/codecrafters-io/shell-starter-go/ports/driven"
)

type StandardIO struct{}

func (s StandardIO) Stdin() io.ReadCloser {
	return os.Stdin
}

func (s StandardIO) Stdout() io.WriteCloser {
	return os.Stdout
}

func (s StandardIO) Stderr() io.WriteCloser {
	return os.Stderr
}

func (s StandardIO) Close() error {
	return nil
}

var _ driven.ForInputOutput = (*StandardIO)(nil)
