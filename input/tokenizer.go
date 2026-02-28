package input

import (
	"io"
	"unicode"
)

type handlerFn func(t *tokenizer, ch rune, last bool) (handlerFn, error)

type tokenizer struct {
	state handlerFn
	args  []string
	buf   []rune
}

func (t *tokenizer) tokenize(text string) (args []string, err error) {
	t.initialize()

	last := len(text) - 1
	for i, c := range text {
		t.state, err = t.state(t, c, i == last)
		if err != nil {
			return nil, err
		}
	}

	return t.complete(), nil
}

func (t *tokenizer) whitespace(ch rune, _ bool) (handlerFn, error) {
	switch ch {
	case '\'':
		return (*tokenizer).singleQuoted, nil
	case '"':
		return (*tokenizer).doubleQuoted, nil
	case '\\':
		return (*tokenizer).wordEscaped, nil
	}

	if !unicode.IsSpace(ch) {
		t.buf = []rune{ch}
		return (*tokenizer).word, nil
	}

	return t.state, nil
}

func (t *tokenizer) word(ch rune, _ bool) (handlerFn, error) {
	switch ch {
	case '\'':
		return (*tokenizer).singleQuoted, nil
	case '"':
		return (*tokenizer).doubleQuoted, nil
	case '\\':
		return (*tokenizer).wordEscaped, nil
	}

	if !unicode.IsSpace(ch) {
		t.buf = append(t.buf, ch)
		return (*tokenizer).word, nil
	}

	t.args = append(t.args, string(t.buf))
	t.buf = nil
	return (*tokenizer).whitespace, nil
}

func (t *tokenizer) wordEscaped(ch rune, _ bool) (handlerFn, error) {
	t.buf = append(t.buf, ch)
	return (*tokenizer).word, nil
}

func (t *tokenizer) singleQuoted(ch rune, last bool) (handlerFn, error) {
	if '\'' == ch {
		return (*tokenizer).word, nil
	}

	t.buf = append(t.buf, ch)
	if last {
		return t.state, io.EOF
	}

	return t.state, nil
}

func (t *tokenizer) doubleQuoted(ch rune, last bool) (handlerFn, error) {
	if '"' == ch {
		return (*tokenizer).word, nil
	}

	if '\\' == ch {
		return (*tokenizer).doubleQuotedEscaped, nil
	}

	t.buf = append(t.buf, ch)
	if last {
		return t.state, io.EOF
	}

	return t.state, nil
}

func (t *tokenizer) doubleQuotedEscaped(ch rune, _ bool) (handlerFn, error) {
	switch ch {
	case '\\':
		t.buf = append(t.buf, ch)
	case '"':
		t.buf = append(t.buf, ch)
	default:
		t.buf = append(t.buf, '\\', ch)
	}

	return (*tokenizer).doubleQuoted, nil
}

func (t *tokenizer) initialize() {
	t.state = (*tokenizer).whitespace
	t.buf = nil
	t.args = nil
}

func (t *tokenizer) complete() []string {
	if len(t.buf) == 0 {
		return t.args
	}

	return append(t.args, string(t.buf))
}
