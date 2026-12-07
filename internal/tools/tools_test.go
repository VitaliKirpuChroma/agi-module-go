package tools

import (
	"errors"
	"testing"
	"time"
)

type fixedClock struct{ t time.Time }

func (c fixedClock) Now() time.Time { return c.t }

type memStore struct {
	lines []string
	err   error
}

func (s *memStore) Append(at time.Time, text string) error {
	if s.err != nil {
		return s.err
	}
	s.lines = append(s.lines, at.Format("2006-01-02 15:04")+" "+text)
	return nil
}

func (s *memStore) List() ([]string, error) { return s.lines, s.err }

var noon = fixedClock{time.Date(2026, 12, 7, 12, 30, 0, 0, time.UTC)}

func TestEveryToolIsATool(t *testing.T) {
	store := &memStore{}
	for _, tool := range []Tool{NewGetTime(noon), NewSaveNote(store, noon), NewListNotes(store)} {
		if tool.Name() == "" || tool.Description() == "" {
			t.Errorf("%T: no name or description", tool)
		}
		if tool.InputSchema()["type"] != "object" {
			t.Errorf("%s: schema type is not object", tool.Name())
		}
	}
}

func TestGetTime(t *testing.T) {
	tool := NewGetTime(noon)
	got, err := tool.Call(Args{})
	if err != nil || got != "Monday 07 December 2026, 12:30 (UTC)" {
		t.Fatalf("got %q, %v", got, err)
	}
	if !tool.ReadOnly() {
		t.Fatal("get_time should be read-only")
	}
}

func TestSaveNote(t *testing.T) {
	store := &memStore{}
	tool := NewSaveNote(store, noon)
	if tool.ReadOnly() {
		t.Fatal("save_note changes something: not read-only")
	}

	got, err := tool.Call(Args{"text": "  buy milk  "})
	if err != nil || got != "Saved." {
		t.Fatalf("got %q, %v", got, err)
	}
	if len(store.lines) != 1 || store.lines[0] != "2026-12-07 12:30 buy milk" {
		t.Fatalf("store: %q", store.lines)
	}

	for _, args := range []Args{{}, {"text": "   "}, {"text": 5}} {
		if _, err := tool.Call(args); err == nil || err.Error() != "text is empty" {
			t.Errorf("Call(%v): %v", args, err)
		}
	}

	store.err = errors.New("disk full")
	if _, err := tool.Call(Args{"text": "x"}); err == nil || err.Error() != "disk full" {
		t.Errorf("store failure: %v", err)
	}
}

func TestListNotes(t *testing.T) {
	store := &memStore{}
	tool := NewListNotes(store)
	if !tool.ReadOnly() {
		t.Fatal("list_notes should be read-only")
	}

	if got, _ := tool.Call(Args{}); got != "No notes yet." {
		t.Fatalf("empty: %q", got)
	}

	store.lines = []string{"2026-12-07 12:30 a", "2026-12-07 12:31 b"}
	if got, _ := tool.Call(Args{}); got != "2026-12-07 12:30 a\n2026-12-07 12:31 b\n" {
		t.Fatalf("got %q", got)
	}

	store.err = errors.New("cannot read")
	if _, err := tool.Call(Args{}); err == nil {
		t.Fatal("store failure not reported")
	}
}

func TestRegistry(t *testing.T) {
	a, b := NewGetTime(noon), NewListNotes(&memStore{})
	r := NewRegistry(a, b)
	if len(r.List()) != 2 || r.List()[0] != a {
		t.Fatalf("list: %v", r.List())
	}
	if got, ok := r.Find("list_notes"); !ok || got != b {
		t.Fatal("find list_notes")
	}
	if _, ok := r.Find("nope"); ok {
		t.Fatal("found a tool that is not there")
	}
}
