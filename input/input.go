package input

import (
	"errors"
	"io"

	"github.com/codecrafters-io/shell-starter-go/linereader"
	"github.com/codecrafters-io/shell-starter-go/ports/driven"
)

const EOF rune = -1

type Reader interface {
	Current() rune
	Next() rune
	SkipWhitespace()
}

func ReadInput(
	lr *linereader.Instance,
	history driven.ForKeepingHistory,
) (Pipeline, error) {
	reader, err := newReader(lr, history)
	if err != nil {
		return nil, err
	}

	return ParsePipeline(reader, []rune{EOF, '\n', '\r'})
}

func newReader(
	lr *linereader.Instance,
	history driven.ForKeepingHistory,
) (Reader, error) {
	reader := &inputReader{lr: lr, history: history}
	_ = reader.Next()
	return reader, nil
}

type inputReader struct {
	lr      *linereader.Instance
	history driven.ForKeepingHistory
	line    []rune
	idx     int
}

func (i *inputReader) Current() rune {
	if i.idx >= len(i.line) {
		return EOF
	}
	return i.line[i.idx]
}

func (i *inputReader) Next() rune {
	i.idx++

	if i.idx >= len(i.line) {
		line, err := i.lr.Readline()
		if errors.Is(err, io.EOF) {
			i.line = []rune("exit\n")
			i.idx = 0
		} else if err == nil {
			i.history.AddHistoryEntry(line)
			i.line = []rune(line + "\n")
			i.idx = 0
		} else {
			return EOF
		}
	}

	return i.line[i.idx]
}

func (i *inputReader) SkipWhitespace() {
	ch := i.Current()
	for ch == ' ' || ch == '\t' {
		ch = i.Next()
	}
}

var _ Reader = (*inputReader)(nil)
