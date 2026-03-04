package input

import (
	"github.com/codecrafters-io/shell-starter-go/linereader"
)

const EOF rune = -1

type Reader interface {
	Current() rune
	Next() rune
	SkipWhitespace()
}

func ReadInput(lr *linereader.Instance) (Pipeline, error) {
	reader, err := newReader(lr)
	if err != nil {
		return nil, err
	}

	return ParsePipeline(reader, []rune{EOF, '\n', '\r'})
}

func newReader(lr *linereader.Instance) (Reader, error) {
	reader := &inputReader{lr: lr}
	_ = reader.Next()
	return reader, nil
}

type inputReader struct {
	lr   *linereader.Instance
	line []rune
	idx  int
}

func (i *inputReader) Current() rune {
	return i.line[i.idx]
}

func (i *inputReader) Next() rune {
	i.idx++

	if i.idx >= len(i.line) {
		line, err := i.lr.Readline()
		if err != nil {
			return EOF
		}

		i.line = []rune(line + "\n")
		i.idx = 0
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
