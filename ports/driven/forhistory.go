package driven

type ForKeepingHistory interface {
	AddHistoryEntry(line string)
	GetHistoryEntries() []string
}
