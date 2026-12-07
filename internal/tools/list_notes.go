package tools

import (
	"strings"

	"agimodule/internal/notes"
)

type ListNotes struct {
	store notes.Store
}

func NewListNotes(store notes.Store) *ListNotes {
	return &ListNotes{store: store}
}

func (*ListNotes) Name() string { return "list_notes" }

func (*ListNotes) Description() string {
	return "The notes kept so far, newest last."
}

func (*ListNotes) InputSchema() map[string]any { return noArgs() }

func (*ListNotes) ReadOnly() bool { return true }

func (t *ListNotes) Call(Args) (string, error) {
	lines, err := t.store.List()
	if err != nil {
		return "", err
	}
	if len(lines) == 0 {
		return "No notes yet.", nil
	}
	return strings.Join(lines, "\n") + "\n", nil
}
