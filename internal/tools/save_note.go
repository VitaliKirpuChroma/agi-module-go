package tools

import (
	"errors"
	"strings"

	"agimodule/internal/clock"
	"agimodule/internal/notes"
)

type SaveNote struct {
	store notes.Store
	clock clock.Clock
}

func NewSaveNote(store notes.Store, c clock.Clock) *SaveNote {
	return &SaveNote{store: store, clock: c}
}

func (*SaveNote) Name() string { return "save_note" }

func (*SaveNote) Description() string {
	return "Keep a short note in this module's notes."
}

func (*SaveNote) InputSchema() map[string]any {
	return map[string]any{
		"type":       "object",
		"properties": map[string]any{"text": map[string]any{"type": "string", "description": "the note, one or two sentences"}},
		"required":   []string{"text"},
	}
}

func (*SaveNote) ReadOnly() bool { return false }

func (t *SaveNote) Call(args Args) (string, error) {
	text, _ := args["text"].(string)
	text = strings.TrimSpace(text)
	if text == "" {
		return "", errors.New("text is empty")
	}
	if err := t.store.Append(t.clock.Now(), text); err != nil {
		return "", err
	}
	return "Saved.", nil
}
