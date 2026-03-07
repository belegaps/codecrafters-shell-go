package driven

type ForKeepingHistory interface {
	AddHistoryEntry(line string)
	GetHistoryEntries() []string
	ReadHistory(fname string) error
	WriteHistory(fname string) error
	UpdateHistory(fname string) error
}
