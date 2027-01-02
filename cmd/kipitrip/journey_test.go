package main

// End-to-end journeys: the real wire() over HTTP on a real SQLite database, behind a kipitid, as kipitworld uses the API.

import (
	"context"
	"log/slog"
	"net/http"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	kipitid "github.com/kipit-labs/kipitid/client"
	"github.com/kipit-labs/kipitid/client/backend/backendtest"
	"github.com/kipit-labs/kipitid/social/spaces"

	"github.com/kipit-labs/kipitrip/internal/config"
	"github.com/kipit-labs/kipitrip/internal/domain"
	"github.com/kipit-labs/kipitrip/internal/infrastructure/sqlite"
)

var want = backendtest.Want

type testApp struct {
	*backendtest.World
	t     *testing.T
	clock *fakeClock
	// remind tells of what is tomorrow, by clock.
	remind func(context.Context) error
}

// fakeClock is the real time until a test moves it.
type fakeClock struct{ at atomic.Pointer[time.Time] }

func (c *fakeClock) Now() time.Time {
	if at := c.at.Load(); at != nil {
		return *at
	}
	return time.Now().UTC()
}

func (c *fakeClock) set(t *testing.T, at string) {
	t.Helper()
	when, err := time.Parse(time.RFC3339, at)
	if err != nil {
		t.Fatal(err)
	}
	c.at.Store(&when)
}

// newTestApp serves wire() on a fresh database.
func newTestApp(t *testing.T) *testApp {
	t.Helper()
	st, err := sqlite.Open(context.Background(), filepath.Join(t.TempDir(), "kipitrip.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	app := &testApp{t: t, clock: &fakeClock{}}
	app.World = backendtest.New(t, "kipitrip", func(k kipitid.Config) backendtest.App {
		cfg := config.Config{OIDCIssuer: k.Issuer, OIDCClientID: k.ClientID, OIDCClientSecret: k.ClientSecret}
		w := wire(t.Context(), cfg, st, app.clock, slog.New(slog.DiscardHandler))
		app.remind = w.remind
		return backendtest.App{Handler: w.handler, Sync: w.kipitid.Sync}
	})
	return app
}

// client is a person in kipitworld.
type client struct {
	*backendtest.Client
	id string
}

// friends are new people, each a friend of the first.
func (a *testApp) friends(ids ...string) []*client {
	a.t.Helper()
	a.Join(ids...)
	a.Friends(ids...)
	var out []*client
	for _, id := range ids {
		out = append(out, &client{a.As(id), id})
	}
	return out
}

// days are a trip's.
type days struct{ starts, ends, zone string }

// trip makes one at kipitid and returns its path here. others are as Group takes them.
func (a *testApp) trip(owner *client, name string, d days, others ...string) string {
	a.t.Helper()
	path := "/api/groups/" + a.Group(name, spaces.Trip, owner.id, others...)
	if d.starts != "" {
		a.edit(owner, path, spaces.Change{Starts: &d.starts, Ends: &d.ends})
	}
	if d.zone != "" {
		want(a.t, "where it is", owner.Do("PATCH", path, map[string]any{"timeZone": d.zone}, nil), http.StatusNoContent)
	}
	return path
}

func idOf(trip string) string { return strings.TrimPrefix(trip, "/api/groups/") }

// edit changes trip at kipitid, in puts someone in it or changes what they may do there, and out takes them out.
func (a *testApp) edit(by *client, trip string, c spaces.Change) {
	a.t.Helper()
	a.Act(func(s *spaces.Service) error { return s.Edit(a.t.Context(), by.id, idOf(trip), c) })
}

func (a *testApp) in(owner *client, trip, id string, role spaces.Role) {
	a.t.Helper()
	a.Act(func(s *spaces.Service) error { return s.SetMember(a.t.Context(), owner.id, idOf(trip), id, role) })
}

func (a *testApp) out(trip, id string) {
	a.t.Helper()
	a.Act(func(s *spaces.Service) error { return s.RemoveMember(a.t.Context(), id, idOf(trip), id) })
}

// add makes something and returns its id.
func add(t *testing.T, c *client, path string, body map[string]any) string {
	t.Helper()
	var out struct{ ID string }
	want(t, "add to "+path, c.Do("POST", path, body, &out), http.StatusCreated)
	return out.ID
}

func read(t *testing.T, c *client, trip string) domain.Plan {
	t.Helper()
	var p domain.Plan
	want(t, "read "+trip, c.Do("GET", trip, nil, &p), http.StatusOK)
	return p
}

// titles are the plan's events by day: 0 the ideas.
func titles(p domain.Plan, day int) string {
	var out []string
	for _, e := range p.Events {
		if e.Day == day {
			out = append(out, e.Title)
		}
	}
	return strings.Join(out, ", ")
}
