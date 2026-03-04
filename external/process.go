package external

import (
	"io"
)

type Process interface {
	io.Closer
	Waiter
}
