package builtins

import (
	"testing"

	"github.com/codecrafters-io/shell-starter-go/require"
)

func TestHistory(t *testing.T) {
	err := History()
	require.NoError(t, err)
}
