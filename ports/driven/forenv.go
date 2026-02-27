package driven

type ForReadingEnv interface {
	getEnv(key string) string
}
