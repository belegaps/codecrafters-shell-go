package driven

import (
	"os"

	"github.com/codecrafters-io/shell-starter-go/ports/driven"
)

func OsEnvironment() driven.ForReadingEnv {
	return &osenv{}
}

type osenv struct{}

func (o *osenv) GetEnv(key string) string {
	return os.Getenv(key)
}

var _ driven.ForReadingEnv = (*osenv)(nil)
