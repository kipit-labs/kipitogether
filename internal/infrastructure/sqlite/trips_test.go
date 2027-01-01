package sqlite

import (
	"context"
	"errors"
	"reflect"
	"testing"
	"time"

	"github.com/kipit-labs/kipitid/accounts"
	"github.com/kipit-labs/kipitid/social/spaces"
	"github.com/kipit-labs/kipitid/social/spaces/spacestest"

	"github.com/kipit-labs/kipitogether/internal/domain"
)

func person(t *testing.T, s *Store, name string) string {
	t.Helper()
	u, err := s.CreateUser(t.Context(), domain.User{Account: accounts.Account{Email: name + "@b.c", Name: name, PasswordHash: "h"}})
	if err != nil {
		t.Fatal(err)
	}
	return u.ID
}

func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

// The trips are spaces: the store passes the contract every spaces.Repo does.
func TestSpacesRepo(t *testing.T) {
	spacestest.Run(t, func(t *testing.T) spacestest.Fixture {
		s := newStore(t)
		return spacestest.Fixture{Repo: s,
			NewPerson:    func(name string) string { return person(t, s, name) },
			DeletePerson: func(id string) { must(t, s.DeleteUser(t.Context(), id)) }}
	})
}

// kipitid's spaces are trips with an id of their own. The sync empties and unlinks one, its plan staying; once unlinked it
// is the app's own, with an owner, or gone when nobody is in it.
func TestSyncedSpaces(t *testing.T) {
	ctx := context.Background()
	s := newStore(t)
	sync := SyncedSpaces{s}
	ana, bo := person(t, s, "ana"), person(t, s, "bo")
	members := func(rs ...spaces.Member) []spaces.Member { return rs }
	put := func(id string, ms []spaces.Member) {
		t.Helper()
		must(t, sync.PutSpace(ctx, spaces.Space{ID: id, Name: "Vercors", Kind: spaces.Trip, Members: ms}))
	}
	put("k1", members(spaces.Member{PersonID: ana, Role: spaces.Owner}, spaces.Member{PersonID: bo, Role: spaces.Editor}))
	trip, err := s.TripOfSpace(ctx, ana, "k1")
	must(t, err)
	if trip.ID == "k1" || trip.Space != "k1" {
		t.Fatalf("trip = %+v", trip)
	}
	must(t, s.SetTimeZone(ctx, trip.ID, "Europe/Paris"))
	must(t, s.SaveEvent(ctx, trip.ID, domain.Event{ID: "e1", Title: "Swim"}, nil))

	made := time.Date(2027, 6, 1, 0, 0, 0, 0, time.UTC)
	must(t, s.AddGuest(ctx, trip.ID, ana, domain.Guest{ID: "g1", Name: "Sam", MadeAt: made}, "hash"))
	if g, p, err := s.GuestOf(ctx, "hash"); err != nil || g.Name != "Sam" || g.By != "ana" || g.Until != "2027-07-01" || p.ID != trip.ID || len(p.Events) != 1 {
		t.Errorf("guest = %+v of %+v, %v", g, p, err)
	}
	must(t, sync.EmptySpace(ctx, "k1"))
	if _, _, err := s.GuestOf(ctx, "hash"); !domain.IsKind(err, domain.ErrNotFound) {
		t.Errorf("emptied, a guest reads it: %v", err)
	}
	if _, err := s.GetTrip(ctx, ana, trip.ID); !domain.IsKind(err, domain.ErrNotFound) {
		t.Errorf("emptied, ana reads it: %v", err)
	}
	put("k1", members(spaces.Member{PersonID: bo, Role: spaces.Viewer})) // in a restricted app: no owner
	p, err := s.GetPlan(ctx, bo, trip.ID)
	if err != nil || len(p.Events) != 1 || p.TimeZone != "Europe/Paris" || p.Role != spaces.Viewer {
		t.Errorf("back = %+v, %v", p, err)
	}
	must(t, sync.UnlinkSpace(ctx, "k1"))
	if got, err := s.GetSpace(ctx, trip.ID); err != nil || !reflect.DeepEqual(got.Members, members(spaces.Member{PersonID: bo, Role: spaces.Owner})) {
		t.Errorf("unlinked = %+v, %v", got, err)
	}

	put("k2", members(spaces.Member{PersonID: ana, Role: spaces.Owner}))
	must(t, sync.EmptySpace(ctx, "k2"))
	must(t, sync.UnlinkSpace(ctx, "k2"))
	must(t, sync.EmptySpace(ctx, "none"))
	must(t, sync.UnlinkSpace(ctx, "none"))
	if n, err := s.db.NewSelect().Table("trips").Count(ctx); err != nil || n != 1 {
		t.Errorf("%d trips, %v", n, err)
	}

	// Once the app left kipitid, its sync writes nothing.
	boss := linked(t, s, "boss@b.c", "Boss", "sub-boss")
	put("k3", members(spaces.Member{PersonID: boss.ID, Role: spaces.Owner}))
	must(t, s.Leave(ctx, idp, boss.ID))
	if err := sync.PutSpace(ctx, spaces.Space{ID: "k4", Name: "x", Kind: spaces.Trip, Members: members(spaces.Member{PersonID: ana, Role: spaces.Owner})}); !errors.Is(err, accounts.ErrLeftKipitid) {
		t.Errorf("a space of the kipitid left: %v", err)
	}
	if ts, err := s.ListTrips(ctx, boss.ID); err != nil || len(ts) != 1 || ts[0].Space != "" {
		t.Errorf("boss's, after leaving = %+v, %v", ts, err)
	}
}

// Someone who takes their account off the app is still in kipitid's spaces, and out of the app's own.
func TestLeaveUserKeepsKipitidsSpaces(t *testing.T) {
	ctx := context.Background()
	s := newStore(t)
	person(t, s, "ana")
	bo := linked(t, s, "bo@b.c", "Bo", "sub-bo")
	ana := person(t, s, "cy")
	in := []spaces.Member{{PersonID: ana, Role: spaces.Owner}, {PersonID: bo.ID, Role: spaces.Editor}}
	must(t, SyncedSpaces{s}.PutSpace(ctx, spaces.Space{ID: "k1", Name: "At kipitid", Kind: spaces.Trip, Members: in}))
	must(t, s.PutSpace(ctx, spaces.Space{ID: "own", Name: "Own", Kind: spaces.Trip, Members: in}))
	must(t, s.LeaveUser(ctx, bo.ID))
	ts, err := s.ListTrips(ctx, bo.ID)
	if err != nil || len(ts) != 1 || ts[0].Space != "k1" || ts[0].Role != spaces.Editor {
		t.Errorf("bo's = %+v, %v", ts, err)
	}
}

// The next trip to leave for is first, then those without dates, then the past ones, the latest first.
func TestListTripsOrder(t *testing.T) {
	ctx := context.Background()
	s := newStore(t)
	ana := person(t, s, "ana")
	for name, d := range map[string][2]string{"past": {"2020-01-01", "2020-01-05"}, "long past": {"2019-01-01", "2019-01-05"},
		"far": {"2990-01-01", "2990-01-05"}, "next": {"2980-01-01", "2980-01-05"}, "someday": {"", ""}} {
		must(t, s.PutSpace(ctx, spaces.Space{ID: name, Name: name, Kind: spaces.Trip, Starts: d[0], Ends: d[1],
			Members: []spaces.Member{{PersonID: ana, Role: spaces.Owner}}}))
	}
	ts, err := s.ListTrips(ctx, ana)
	must(t, err)
	var got []string
	for _, x := range ts {
		got = append(got, x.Name)
	}
	if want := []string{"next", "far", "someday", "past", "long past"}; !reflect.DeepEqual(got, want) {
		t.Errorf("order = %v, want %v", got, want)
	}
}

// A new event is its day's last, and so is one that comes from another day; one saved without a word of its place stays.
func TestSaveEventOrder(t *testing.T) {
	ctx := t.Context()
	s := newStore(t)
	ana := person(t, s, "ana")
	sp := spaces.Space{ID: "t1", Name: "Vercors", Kind: spaces.Trip, Members: []spaces.Member{{PersonID: ana, Role: spaces.Owner}}}
	must(t, s.PutSpace(ctx, sp))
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
