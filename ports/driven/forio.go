package driven

import "io"

type ForInputOutput interface {
	io.Closer

	Stdin() io.Reader
	Stdout() io.Writer
	Stderr() io.Writer
}
