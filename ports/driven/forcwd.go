package driven

type ForManagingCwd interface {
	GetCwd() (string, error)
	ChangeDir(dir string) error
}
