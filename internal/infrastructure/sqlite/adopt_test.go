package sqlite

import (
	"database/sql"
	"io/fs"
	"path/filepath"
	"slices"
	"testing"
	"testing/fstest"

	"github.com/kipit-labs/kipitid/social/spaces"

	"github.com/kipit-labs/kipitrip/internal/domain"
)

// migratedBefore is a new database file migrated up to the migration named version, not included.
func migratedBefore(t *testing.T, version string) (string, *sql.DB) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "k.db")
	before := fstest.MapFS{}
	all, _ := fs.ReadDir(migrations, "migrations")
	for _, e := range all {
		if e.Name() < version {
			b, _ := fs.ReadFile(migrations, "migrations/"+e.Name())
			before[e.Name()] = &fstest.MapFile{Data: b}
		}
	}
	db, err := openDB(t.Context(), path, before)
	must(t, err)
	return path, db
}

// A database from when kipitrip had accounts and trips of its own: people and trips take their ids at kipitid, with all that
// is in the plans; a trip only kipitrip knew waits to be made there.
func TestAdopt(t *testing.T) {
	ctx := t.Context()
	path, db := migratedBefore(t, "00008")
	const at = "'2027-01-01 00:00:00+00:00'"
	for _, q := range []string{
		"INSERT INTO users (id, email, name, password_hash, created_at, kipitid_banned) VALUES ('a', 'a@b.c', 'Ana', 'h', " + at + ", 0), ('b', 'b@b.c', 'Bo', 'h', " + at + ", 1)",
		"INSERT INTO identities (id, user_id, issuer, subject, created_at) VALUES ('i', 'a', 'https://id.example.com', 'ANA', " + at + "), ('j', 'b', 'https://id.example.com', 'BO', " + at + ")",
		"INSERT INTO push_subscriptions VALUES ('p', 'a', 'Phone', 'https://push', 'x', 'y', " + at + ")",
		"INSERT INTO trips (id, kipitid_space, name, kind, starts, ends, time_zone, reminded_for) VALUES ('t', 'TRIP', 'Vercors', 'trip', '2027-06-11', '2027-06-13', 'Europe/Paris', '2027-06-11'), " +
			"('u', NULL, 'Ours', 'trip', '', '', '', ''), ('f', 'FLAT', 'Flat', 'flat', '', '', '', '')",
		"INSERT INTO trip_members VALUES ('t', 'a', 'owner', 0), ('t', 'b', 'editor', 1), ('u', 'b', 'owner', 0), ('f', 'a', 'owner', 0)",
		"INSERT INTO events (id, trip_id, day, position, title, note, place, starts, ends, version) VALUES ('e', 't', 1, 1, 'Lake', '', '', '', '', 1), ('o', 'u', 0, 1, 'Swim', '', '', '', '', 1)",
		"INSERT INTO event_votes VALUES ('e', 'b')",
		`INSERT INTO event_hikes VALUES ('e', 'a', '{"id":"h","name":"Lake"}', 'null')`,
		`INSERT INTO trip_walks VALUES ('t', 'w', 'b', '{"id":"w","name":"Walk","startedAt":"2027-06-12T07:00:00Z"}', 'null')`,
		"INSERT INTO photo_clocks VALUES ('t', 'BO', 60)",
		"INSERT INTO todos (id, trip_id, text, person_id, due, version) VALUES ('d', 't', 'Book', 'b', '', 1)",
		"INSERT INTO polls (id, trip_id, question, dates, created_by) VALUES ('q', 't', 'Up at 5?', 0, 'a')",
		"INSERT INTO poll_options (id, poll_id, position, starts, ends) VALUES ('qo', 'q', 0, '', '')",
		"INSERT INTO poll_votes VALUES ('qo', 'b', 'yes')",
		"INSERT INTO guests VALUES ('g', 't', 'Sam', 'hash', " + at + ", NULL, 'a')",
		"INSERT INTO guest_event_votes VALUES ('e', 'g')",
		"INSERT INTO packing (id, trip_id, text, shared, person_id) VALUES ('k', 't', 'Tent', 1, 'b')",
		"INSERT INTO packed VALUES ('k', 'b')",
		"INSERT INTO calendar_links VALUES ('a', 'ana''s'), ('b', 'bo''s')",
	} {
		if _, err := db.ExecContext(ctx, q); err != nil {
			t.Fatalf("%s: %v", q, err)
		}
	}
	_ = db.Close()
	s, err := Open(ctx, path)
	must(t, err)
	defer s.Close()
	p, err := s.GetPlan(ctx, "ANA", "TRIP")
	must(t, err)
	if p.Name != "Vercors" || p.TimeZone != "Europe/Paris" || len(p.Members) != 2 || p.Members[1].Person != (domain.Person{ID: "BO", Name: "Bo"}) ||
		len(p.Guests) != 1 || p.Guests[0].Name != "Sam" {
		t.Errorf("the trip %+v", p)
	}
	if e := p.Events; len(e) != 1 || !slices.Equal(e[0].Votes, []string{"BO", "g"}) || e[0].Hike == nil || e[0].Hike.Owner != "ANA" {
		t.Errorf("its events %+v", e)
	}
	if len(p.Todos) != 1 || p.Todos[0].Person != "BO" || len(p.Packing) != 1 || p.Packing[0].Person != "BO" || !slices.Equal(p.Packing[0].Packed, []string{"BO"}) ||
		len(p.Polls) != 1 || p.Polls[0].By != "ANA" || p.Polls[0].Options[0].Answers["BO"] != domain.Yes {
		t.Errorf("the rest of it %+v %+v %+v", p.Todos, p.Packing, p.Polls)
	}
	if ws, err := s.TripWalks(ctx, "TRIP"); err != nil || len(ws) != 1 || ws[0].Owner != "BO" {
		t.Errorf("walks %+v, %v", ws, err)
	}
	if cs, err := s.PhotoClocks(ctx, "TRIP"); err != nil || cs["BO"] != 60 {
		t.Errorf("clocks %v, %v", cs, err)
	}
	if who, err := s.UserOfCalendar(ctx, "ana's"); err != nil || who != "ANA" {
		t.Errorf("ana's calendar is %q's, %v", who, err)
	}
	if who, err := s.UserOfCalendar(ctx, "bo's"); err == nil {
		t.Errorf("the calendar of someone banned opens: %q", who)
	}
	if rs, err := s.DueReminders(ctx, "2027-06-10", "2027-06-12"); err != nil || len(rs) != 0 {
		t.Errorf("told again %+v, %v", rs, err)
	}
	var moving []string
	if err := s.db.NewRaw("SELECT id FROM groups_to_move").Scan(ctx, &moving); err != nil || !slices.Equal(moving, []string{"u"}) {
		t.Errorf("to make at kipitid %v, %v", moving, err)
	}
	g, err := s.Group(ctx, "u")
	if err != nil || g.Name != "Ours" || g.Kind != spaces.Trip || !slices.Equal(g.Members, []spaces.Member{{PersonID: "BO", Role: spaces.Owner}}) {
		t.Errorf("one to make %+v, %v", g, err)
	}
	// The rules still hold by the new ids: a group gone takes its plan, someone gone their hike's copy.
	must(t, s.DeleteGroup(ctx, "TRIP"))
	for _, table := range []string{"group_members", "group_walks", "event_hikes", "polls", "guests", "packing", "photo_clocks", "todos"} {
		if n, err := s.db.NewSelect().Table(table).Where("1 = 1").Count(ctx); err != nil || table != "group_members" && n != 0 || table == "group_members" && n != 2 {
			t.Errorf("%d left in %s, %v", n, table, err)
		}
	}
	var on int
	if err := s.db.NewRaw("PRAGMA foreign_keys").Scan(ctx, &on); err != nil || on != 1 {
		t.Errorf("foreign keys %d, %v", on, err)
	}
}
