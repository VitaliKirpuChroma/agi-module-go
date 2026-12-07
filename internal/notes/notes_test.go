package notes

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
	"time"
)

func TestFileStore(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "data")
	s := NewFileStore(dir)

	lines, err := s.List()
	if err != nil || len(lines) != 0 {
		t.Fatalf("empty store: %v, %v", lines, err)
	}

	at := time.Date(2026, 12, 7, 9, 5, 0, 0, time.UTC)
	if err := s.Append(at, "buy milk"); err != nil {
		t.Fatal(err)
	}
	if err := s.Append(at.Add(time.Hour), "call Anna"); err != nil {
		t.Fatal(err)
	}

	lines, err = s.List()
	want := []string{"2026-12-07 09:05 buy milk", "2026-12-07 10:05 call Anna"}
	if err != nil || !reflect.DeepEqual(lines, want) {
		t.Fatalf("got %q, %v; want %q", lines, err, want)
	}

	b, _ := os.ReadFile(filepath.Join(dir, "notes.txt"))
	if string(b) != "2026-12-07 09:05 buy milk\n2026-12-07 10:05 call Anna\n" {
		t.Fatalf("file: %q", b)
	}
}
