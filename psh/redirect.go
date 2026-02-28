package psh

import (
	"fmt"
	"os"
	"regexp"
	"strconv"

	"github.com/codecrafters-io/shell-starter-go/adapters/driven/forinout"
	"github.com/codecrafters-io/shell-starter-go/ports/driven"
)

func Redirect(inout driven.ForInputOutput, args []string) (driven.ForInputOutput, []string, error) {
	r := redirecter{
		inout: inout,
	}
	return r.processArgs(args)
}

type stateFn func(r *redirecter, arg string) (stateFn, error)

type redirecter struct {
	inout  driven.ForInputOutput
	args   []string
	state  stateFn
	fileno int
	append bool
}

var redirectRegex = regexp.MustCompile(`^(\d*)(>>?)$`)

func (r *redirecter) processArgs(args []string) (inout driven.ForInputOutput, argsOut []string, err error) {
	r.state = (*redirecter).argument
	for _, arg := range args {
		r.state, err = r.state(r, arg)
		if err != nil {
			return nil, nil, err
		}
	}
	return r.inout, r.args, nil
}

func (r *redirecter) argument(arg string) (state stateFn, err error) {
	groups := redirectRegex.FindStringSubmatch(arg)
	if groups == nil {
		r.args = append(r.args, arg)
		return r.state, nil
	}

	r.fileno = 1
	if groups[1] != "" {
		r.fileno, err = strconv.Atoi(groups[1])
		if err != nil {
			return r.state, err
		}
	}

	r.append = groups[2] == ">>"

	return (*redirecter).target, nil
}

func (r *redirecter) target(arg string) (state stateFn, err error) {
	redirectIO := forinout.NewRedirectIO(r.inout)

	fileMode := os.O_CREATE | os.O_WRONLY
	if r.append {
		fileMode |= os.O_APPEND
	}

	file, err := os.OpenFile(arg, fileMode, 0644)
	if err != nil {
		return r.state, err
	}

	if r.fileno == 1 {
		redirectIO.RedirectOutTo(file)
	} else if r.fileno == 2 {
		redirectIO.RedirectErrTo(file)
	} else {
		return r.state, fmt.Errorf("redirect only supported for stdout or stderr")
	}

	r.inout = redirectIO
	return (*redirecter).argument, nil
}
