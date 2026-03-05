package driven

import "io"

type ForInputOutput interface {
	io.Closer

	Stdin() io.ReadCloser
	Stdout() io.WriteCloser
	Stderr() io.WriteCloser
}
