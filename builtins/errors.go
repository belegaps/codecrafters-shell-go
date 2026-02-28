package builtins

import "errors"

var IllegalArgumentError = errors.New("illegal argument")

var ErrExit = errors.New("builtin command error")
