package sqlite

import (
	"errors"
	"reflect"
	"testing"
	"time"

	"github.com/kipit-labs/kipitid/social/spaces"

	"github.com/kipit-labs/kipitrip/internal/domain"
)

// kipitid's sync writes the groups. One emptied keeps its plan for who comes back, and no guest reads it meanwhile; one
// deleted goes with all of it. Those who stay through a change keep what is theirs there.
func TestGroups(t *testing.T) {
	ctx := t.Context()
	s := newStore(t)
	ana, bo := person(t, s, "ana"), person(t, s, "bo")
	owner, viewer := spaces.Member{PersonID: ana, Role: spaces.Owner}, spaces.Member{PersonID: bo, Role: spaces.Viewer}
	folded := time.Date(2027, 7, 1, 0, 0, 0, 0, time.UTC)
	g := spaces.Space{ID: "k1", Name: "Vercors", Kind: spaces.Trip, Starts: "2027-06-11", Ends: "2027-06-13", ArchivedAt: &folded, Members: []spaces.Member{owner, viewer}}
	must(t, s.PutGroup(ctx, g))
	got, err := s.Group(ctx, "k1")
	if err != nil || !got.ArchivedAt.Equal(folded) {
		t.Errorf("group = %+v, %v", got, err)
	}
	if got.ArchivedAt = g.ArchivedAt; !reflect.DeepEqual(got, g) {
		t.Errorf("group = %+v, want %+v", got, g)
	}
	must(t, s.SetTimeZone(ctx, "k1", "Europe/Paris"))
	must(t, s.SaveEvent(ctx, "k1", domain.Event{ID: "e1", Title: "Swim"}, nil))
	must(t, s.SaveWalk(ctx, "k1", domain.Walk{ID: "w1", Owner: bo}))
	must(t, s.AddGuest(ctx, "k1", ana, domain.Guest{ID: "g1", Name: "Sam", MadeAt: folded}, "hash"))
	g.Members = []spaces.Member{viewer, owner}
	must(t, s.PutGroup(ctx, g))
	if ws, err := s.TripWalks(ctx, "k1"); err != nil || len(ws) != 1 {
		t.Errorf("bo's walk = %+v, %v", ws, err)
	}
	if q, p, err := s.GuestOf(ctx, "hash"); err != nil || q.Name != "Sam" || q.By != "ana" || q.Until != "2027-06-20" || p.ID != "k1" || len(p.Events) != 1 || p.Members[0].Person.ID != bo {
		t.Errorf("guest = %+v of %+v, %v", q, p, err)
	}
	must(t, s.EmptyGroup(ctx, "k1"))
	if _, _, err := s.GuestOf(ctx, "hash"); !errors.Is(err, domain.ErrNotFound) {
		t.Errorf("emptied, a guest reads it: %v", err)
	}
	if _, err := s.GetTrip(ctx, ana, "k1"); !errors.Is(err, domain.ErrNotFound) {
		t.Errorf("emptied, ana reads it: %v", err)
	}
	g.Members = []spaces.Member{viewer} // in an app not everyone may use: no owner
	must(t, s.PutGroup(ctx, g))
	p, err := s.GetPlan(ctx, bo, "k1")
	if err != nil || len(p.Events) != 1 || p.TimeZone != "Europe/Paris" || p.Role != spaces.Viewer {
		t.Errorf("back = %+v, %v", p, err)
	}
	if ws, err := s.TripWalks(ctx, "k1"); err != nil || len(ws) != 0 {
		t.Errorf("bo's walk, after = %+v, %v", ws, err)
	}
	must(t, s.DeleteGroup(ctx, "k1"))
	if _, err := s.Group(ctx, "k1"); !errors.Is(err, domain.ErrNotFound) {
		t.Errorf("deleted: %v", err)
	}
	if n, err := s.db.NewSelect().Table("events").Count(ctx); err != nil || n != 0 {
		t.Errorf("%d events left, %v", n, err)
	}
	must(t, s.EmptyGroup(ctx, "none"))
	must(t, s.DeleteGroup(ctx, "none"))
}

// A new event is its day's last, and so is one that comes from another day; one saved without a word of its place stays.
func TestSaveEventOrder(t *testing.T) {
	ctx := t.Context()
	s := newStore(t)
	ana := person(t, s, "ana")
	g := spaces.Space{ID: "t1", Name: "Vercors", Kind: spaces.Trip, Members: []spaces.Member{{PersonID: ana, Role: spaces.Owner}}}
	must(t, s.PutGroup(ctx, g))
	for _, id := range []string{"a", "b", "c"} {
		must(t, s.SaveEvent(ctx, "t1", domain.Event{ID: id, Day: 1, Title: id}, nil))
	}
	must(t, s.SaveEvent(ctx, "t1", domain.Event{ID: "idea", Title: "idea"}, nil))
	first := "a"
	must(t, s.SaveEvent(ctx, "t1", domain.Event{ID: "c", Day: 1, Title: "c", Version: 1}, &first))
	must(t, s.SaveEvent(ctx, "t1", domain.Event{ID: "a", Day: 1, Title: "a", Version: 1}, nil))
	must(t, s.SaveEvent(ctx, "t1", domain.Event{ID: "idea", Day: 1, Title: "idea", Version: 1}, nil))
	p, err := s.GetPlan(ctx, ana, "t1")
	must(t, err)
	var got []string
	for _, e := range p.Events {
		got = append(got, e.ID)
	}
	if want := []string{"c", "a", "b", "idea"}; !reflect.DeepEqual(got, want) {
		t.Errorf("order = %v, want %v", got, want)
	}
}
