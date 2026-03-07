package driven

import (
	"os"
	"strings"

	"github.com/codecrafters-io/shell-starter-go/ports/driven"
)

type hooks struct {
	add func(string)
}
type historyRepository struct {
	entries      []string
	hooks        hooks
	writeOffsets map[string]int
}

func NewHistoryRepository() driven.ForKeepingHistory {
	return &historyRepository{
		writeOffsets: make(map[string]int),
	}
}

func NewHistoryRepositoryEx(addHook func(string)) driven.ForKeepingHistory {
	return &historyRepository{
		hooks: hooks{
			add: addHook,
		},
		writeOffsets: make(map[string]int),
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

func (h *historyRepository) ReadHistory(fname string) error {
	contents, err := os.ReadFile(fname)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}

	for _, line := range strings.Split(string(contents), "\n") {
		line = strings.TrimSpace(line)
		if line != "" {
			h.AddHistoryEntry(line)
		}
	}

	h.writeOffsets[fname] = len(h.entries)
	return nil
}

func (h *historyRepository) WriteHistory(fname string) error {
	err := writeHistory(h.entries, fname, os.O_WRONLY|os.O_CREATE|os.O_TRUNC)
	if err != nil {
		return err
	}

	h.writeOffsets[fname] = len(h.entries)
	return nil
}

func (h *historyRepository) UpdateHistory(fname string) error {
	offset, found := h.writeOffsets[fname]
	if !found {
		offset = 0
	}

	err := writeHistory(h.entries[offset:], fname, os.O_WRONLY|os.O_CREATE|os.O_APPEND)
	if err != nil {
		return err
	}

	h.writeOffsets[fname] = len(h.entries)
	return nil
}

var _ driven.ForKeepingHistory = (*historyRepository)(nil)

func writeHistory(history []string, file string, mode int) error {
	f, err := os.OpenFile(file, mode, 0644)
	if err != nil {
		return err
	}
	defer func(f *os.File) {
		_ = f.Close()
	}(f)

	for _, line := range history {
		_, err = f.WriteString(line + "\n")
		if err != nil {
			return err
		}
	}

	return nil
}
