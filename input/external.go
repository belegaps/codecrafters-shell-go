package input

import (
	"fmt"
	"os"
	"os/exec"

	"github.com/codecrafters-io/shell-starter-go/external"
	"github.com/codecrafters-io/shell-starter-go/files"
	"github.com/codecrafters-io/shell-starter-go/ports/driven"
	"github.com/codecrafters-io/shell-starter-go/walk"
)

func execute(
	inout driven.ForInputOutput,
	env driven.ForReadingEnv,
	cmd string,
	args []string,
) (external.Process, error) {
	execCmd, err := findCommand(inout, env.GetEnv("PATH"), cmd, args)
	if err != nil {
		return nil, err
	}

	execCmd.Stderr = inout.Stderr()
	execCmd.Stdout = inout.Stdout()
	execCmd.Stdin = inout.Stdin()

	err = execCmd.Start()
	if err != nil {
		return nil, err
	}

	return newExternalProcess(execCmd), nil
}

func findCommand(inout driven.ForInputOutput, pathEnv string, arg0 string, args []string) (*exec.Cmd, error) {
	executable, err := walk.SearchPath(pathEnv, files.IsExecutable, arg0)
	if err != nil {
		return nil, err
	}

	if executable == "" {
		_, err = inout.Stderr().Write([]byte(fmt.Sprintf("%s: not found\n", arg0)))
		return nil, os.ErrNotExist
	}

	cmd := exec.Command(executable, args...)
	cmd.Args[0] = arg0

	return cmd, nil
}

type externalProcess struct {
	errResult error
	cmd       *exec.Cmd
	wait      chan chan error
}

func newExternalProcess(cmd *exec.Cmd) *externalProcess {
	proc := externalProcess{
		cmd:  cmd,
		wait: make(chan chan error),
	}

	done := make(chan error)
	go proc.monitorProcess(done)
	go proc.eventLoop(done)
	return &proc
}

func (e *externalProcess) Close() error {
	close(e.wait)
	return nil
}

func (e *externalProcess) Wait() (err error) {
	ch := make(chan error)
	defer func() {
		if r := recover(); r != nil {
			err = e.errResult
		}
		close(ch)
	}()
	e.wait <- ch
	err = <-ch
	return err
}

func (e *externalProcess) monitorProcess(done chan error) {
	err := e.cmd.Wait()
	done <- err
}

func (e *externalProcess) eventLoop(done chan error) {
	var waiters []chan error
	var err error

	exited := false

loop:
	for {
		select {
		case err = <-done:
			exited = true
			e.errResult = err
			for _, waiter := range waiters {
				waiter <- err
			}
			waiters = nil

		case waiter, ok := <-e.wait:
			if !ok {
				break loop
			}
			if exited {
				waiter <- err
			} else {
				waiters = append(waiters, waiter)
			}
		}
	}
	close(done)
}

var _ external.Process = (*externalProcess)(nil)
