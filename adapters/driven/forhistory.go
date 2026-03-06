package driven

import "github.com/codecrafters-io/shell-starter-go/ports/driven"

type hooks struct {
	add func(string)
}
type historyRepository struct {
	entries []string
	hooks   hooks
}

func NewHistoryRepository() driven.ForKeepingHistory {
	return &historyRepository{}
}

func NewHistoryRepositoryEx(addHook func(string)) driven.ForKeepingHistory {
	return &historyRepository{
		hooks: hooks{
			add: addHook,
		},
	}
}

func (h *historyRepository) AddHistoryEntry(line string) {
	h.entries = append(h.entries, line)
	if h.hooks.add != nil {
		h.hooks.add(line)
	}
}

func (h *historyRepository) GetHistoryEntries() []string {
	return h.entries
}

var _ driven.ForKeepingHistory = (*historyRepository)(nil)
