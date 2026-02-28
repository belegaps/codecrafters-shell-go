package builtins

import (
	"testing"

	"github.com/codecrafters-io/shell-starter-go/adapters/driven/forinout"
)

func TestEcho(t *testing.T) {
	tests := []struct {
		name     string
		args     []string
		validate func(t *testing.T, value string)
		wantErr  bool
	}{
		{name: "Simple output", args: []string{"Hello, world!"}, validate: expect("Hello, world!\n"), wantErr: false},
		{name: "Split arguments", args: []string{"Hello", "world"}, validate: expect("Hello world\n"), wantErr: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			inout := &forinout.BufferedIO{}

			err := Echo(inout, tt.args)
			if err != nil {
				if !tt.wantErr {
					t.Errorf("echo() error = %v, wantErr %v", err, tt.wantErr)
				}
			} else {
				if tt.wantErr {
					t.Errorf("echo() error = %v, wantErr %v", err, tt.wantErr)
				}
				written := inout.Out.Bytes()
				tt.validate(t, string(written))
			}
		})
	}
}

func expect(want string) func(t *testing.T, output string) {
	return func(t *testing.T, output string) {
		t.Helper()

		if output != want {
			t.Errorf("expected \"%s\", got \"%s\"", want, output)
		}
	}
}
