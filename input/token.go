package input

import (
	"regexp"
	"slices"
	"strconv"
)

type TokenType int

const (
	ArgumentToken TokenType = iota
	RedirectToken
)

type Token interface {
	Type() TokenType
	Contents() string
}

var redirectRegex = regexp.MustCompile(`^(\d*)(>>?)(.*)$`)

func ParseToken(inp Reader, terminals []rune) (tk Token) {
	rnTerminals := append(terminals, ' ', '\t')

	runes := parseRunes(inp, rnTerminals)

	groups := redirectRegex.FindStringSubmatch(string(runes))
	if len(groups) == 0 {
		return argument(runes)
	}

	if groups[3] == "" {
		inp.SkipWhitespace()

		target := parseRunes(inp, rnTerminals)
		groups = append(groups[:3], string(target))
	}

	return Redirect(groups)
}

func parseRunes(inp Reader, terminals []rune) (runes []rune) {
loop:
	for {
		ch := inp.Current()

		if slices.Contains(terminals, ch) {
			break
		}

		switch ch {
		case '\'':
			quoted := parseSingleQuotes(inp)
			runes = append(runes, quoted...)

		case '"':
			quoted := parseDoubleQuotes(inp)
			runes = append(runes, quoted...)

		case '\\':
			ch = inp.Next()
			if ch == EOF {
				break loop
			}
			runes = append(runes, ch)
			ch = inp.Next()

		default:
			runes = append(runes, ch)
			inp.Next()
		}
	}
	return runes
}

func parseSingleQuotes(inp Reader) (runes []rune) {
	if inp.Current() != '\'' {
		return nil
	}
loop:
	for {
		ch := inp.Next()
		switch ch {
		case EOF:
			break loop
		case '\'':
			inp.Next()
			break loop
		default:
			runes = append(runes, ch)
		}
	}
	return runes
}

func parseDoubleQuotes(inp Reader) (runes []rune) {
	if inp.Current() != '"' {
		return nil
	}
loop:
	for {
		ch := inp.Next()
		switch ch {
		case EOF:
			break loop

		case '"':
			inp.Next()
			break loop

		case '\\':
			ch = inp.Next()
			if ch == EOF {
				break loop
			}
			runes = append(runes, ch)

		default:
			runes = append(runes, ch)
		}
	}
	return runes
}

type argument string

func (a argument) Type() TokenType {
	return ArgumentToken
}

func (a argument) Contents() string {
	return string(a)
}

type Redirect []string

func (r Redirect) Type() TokenType {
	return RedirectToken
}

func (r Redirect) Contents() string {
	return r[0]
}

func (r Redirect) FileDesc() int {
	if r[1] == "" {
		return 1
	}
	fd, _ := strconv.Atoi(r[1])
	return fd
}

func (r Redirect) Mode() string {
	return r[2]
}

func (r Redirect) Target() string {
	return r[3]
}
