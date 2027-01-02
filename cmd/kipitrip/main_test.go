package main

import (
	"os"
	"path/filepath"
	"testing"
)

// The database of before 0.13 is taken over with what isn't written in it yet, once: today's is never replaced.
func TestTakeOver(t *testing.T) {
	dir := t.TempDir()
	before, now := filepath.Join(dir, "kipitogether.db"), filepath.Join(dir, "kipitrip.db")
	write := func(path, text string) {
		t.Helper()
		if err := os.WriteFile(path, []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	take := func(db, wal string) {
		t.Helper()
		if err := takeOver(before, now); err != nil {
			t.Fatal(err)
		}
		for path, want := range map[string]string{now: db, now + "-wal": wal} {
			if got, err := os.ReadFile(path); err != nil || string(got) != want {
				t.Fatalf("%s: %q, %v, want %q", path, got, err, want)
			}
		}
	}
	if err := takeOver(before, now); err != nil {
		t.Fatal("a first start:", err)
	}
	write(before, "trips")
	write(before+"-wal", "the last ones")
	take("trips", "the last ones")
	write(before, "older")
	take("trips", "the last ones")
}
