package builtins

import (
	"os"
	"testing"

	"github.com/codecrafters-io/shell-starter-go/ports/driven"
)

func TestPwd(t *testing.T) {
	forcwd := Cwd{
		cwd: "/tmp",
	}

	var output []string
	err := Pwd(&forcwd, func(value string) (int, error) {
		output = append(output, value)
		return len(value), nil
	})
	expectNoErr(t, err)

	if len(output) != 1 {
		t.Errorf("output = %v; want %v", output, []string{forcwd.cwd})
	}

	if output[0] != "/tmp\n" {
		t.Errorf("expected '%s\\n'; got %v", forcwd.cwd, output)
	}
}

func expectNoErr(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

type Cwd struct {
	cwd string
}

func (c *Cwd) ChangeDir(_ string) error {
	return os.ErrNotExist
}

func (c *Cwd) GetCwd() (string, error) {
	return c.cwd, nil
}

var _ driven.ForManagingCwd = (*Cwd)(nil)
