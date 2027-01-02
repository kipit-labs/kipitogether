package sqlite

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/kipit-labs/kipitid/client"
	"github.com/kipit-labs/kipitid/client/backend"
)

func newStore(t *testing.T) *Store {
	t.Helper()
	s, err := Open(context.Background(), filepath.Join(t.TempDir(), "kipitrip.db"))
	must(t, err)
	t.Cleanup(func() { _ = s.Close() })
	return s
}

func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

// person is someone kipitid's sync wrote, by their name.
func person(t *testing.T, s *Store, name string) string {
	t.Helper()
	must(t, backend.NewStore(s.DB()).UpsertUser(t.Context(), client.User{Subject: name, Name: name}))
	return name
}
