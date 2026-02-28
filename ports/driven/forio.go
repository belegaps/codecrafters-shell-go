package driven

import "io"

type ForInputOutput interface {
	Stdin() io.Reader
	Stdout() io.Writer
	Stderr() io.Writer
}
