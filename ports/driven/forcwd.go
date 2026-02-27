package driven

type ForManagingCwd interface {
	IsAbs(path string) bool

	GetCwd() (string, error)

	IsDir(path string) (bool, error)

	ChangeDir(dir string) error

	GetHomeDir() (string, error)
}
