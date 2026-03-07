package main

import (
	"errors"
	"io"

	driven2 "github.com/codecrafters-io/shell-starter-go/adapters/driven"
	"github.com/codecrafters-io/shell-starter-go/adapters/driven/forinout"
	"github.com/codecrafters-io/shell-starter-go/input"
	"github.com/codecrafters-io/shell-starter-go/linereader"
)

func main() {
	inout := &forinout.StandardIO{}
	env := driven2.OsEnvironment()
	wd := driven2.OsForManagingCwd{}
	br := driven2.NewBellRinger(inout)

	lr, err := linereader.NewLineReader(inout, env, wd, br)
	if err != nil {
		panic(err)
	}
	defer mustClose(lr)

	history := driven2.NewHistoryRepositoryEx(func(line string) {
		_ = lr.AddHistory(line)
	})

	histfile := env.GetEnv("HISTFILE")
	if histfile != "" {
		err = history.ReadHistory(histfile)
		if err != nil {
			panic(err)
		}

		defer func() {
			_ = history.UpdateHistory(histfile)
		}()
	}

	for {
		pipeline, err := input.ReadInput(lr, history)
		if err == nil {
			err = pipeline.Execute(inout, env, history)
		}

		if errors.Is(err, io.EOF) {
			break
		}
	}
}

func mustClose(rl io.Closer) {
	err := rl.Close()
	if err != nil {
		panic(err)
	}
}
