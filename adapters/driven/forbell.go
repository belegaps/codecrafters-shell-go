package driven

import "github.com/codecrafters-io/shell-starter-go/ports/driven"

func NewBellRinger(inout driven.ForInputOutput) driven.ForRingingTheBell {
	return &bellRinger{inout}
}

type bellRinger struct {
	inout driven.ForInputOutput
}

func (b *bellRinger) YankTheRope() {
	_, _ = b.inout.Stdout().Write([]byte{0x07})
}

var _ driven.ForRingingTheBell = (*bellRinger)(nil)
