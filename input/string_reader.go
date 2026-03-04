package input

func newStringReader(s string) Reader {
	return &stringReader{
		runes: []rune(s),
	}
}

type stringReader struct {
	runes []rune
	idx   int
}

func (s *stringReader) Current() rune {
	if s.idx >= len(s.runes) {
		return EOF
	}
	return s.runes[s.idx]
}

func (s *stringReader) Next() rune {
	if s.idx < len(s.runes) {
		s.idx++
	}
	return s.Current()
}

func (s *stringReader) SkipWhitespace() {
	ch := s.Current()
	for ch == ' ' || ch == '\t' {
		ch = s.Next()
	}
}

var _ Reader = (*stringReader)(nil)
