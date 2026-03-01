package driven

type ForReadingEnv interface {
	GetEnv(key string) string
}
