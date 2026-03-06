package driven

import "github.com/codecrafters-io/shell-starter-go/ports/driven"

type historyRepository struct {
	entries []string
}

func NewHistoryRepository() driven.ForKeepingHistory {
	return &historyRepository{}
}

func (h *historyRepository) AddHistoryEntry(line string) {
	h.entries = append(h.entries, line)
}

func (h *historyRepository) GetHistoryEntries() []string {
	return h.entries
}

var _ driven.ForKeepingHistory = (*historyRepository)(nil)
