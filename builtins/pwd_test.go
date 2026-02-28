package builtins

import (
	"fmt"
	"testing"

	"github.com/codecrafters-io/shell-starter-go/adapters/driven/forinout"
)

func TestPwd(t *testing.T) {
	forcwd := workingDir{
		cwd: "/tmp",
	}

	want := fmt.Sprintf("%s\n", forcwd.cwd)
	inout := &forinout.BufferedIO{}

	err := Pwd(inout, &forcwd)
	expectNoErr(t, err)

	got := inout.Out.String()
	if got != want {
		t.Errorf("expected output %q; got %q", want, got)
	}
}
