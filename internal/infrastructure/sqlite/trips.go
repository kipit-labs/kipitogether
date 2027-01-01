package sqlite

import (
	"context"
	"time"

	"github.com/kipit-labs/kipitid/client"
	"github.com/kipit-labs/kipitid/social/spaces"
	"github.com/uptrace/bun"

	"github.com/kipit-labs/kipitogether/internal/domain"
	"github.com/kipit-labs/kipitogether/internal/ids"
)

var (
	_ domain.TripRepository = (*Store)(nil)
	_ spaces.Repo           = (*Store)(nil)
	_ client.SpaceCopy      = SyncedSpaces{}
)

type tripRow struct {
	bun.BaseModel `bun:"table:trips,alias:t"`

	ID           string `bun:"id,pk"`
	KipitidSpace string `bun:",nullzero"`
	Name         string
	Kind         spaces.Kind
	Starts       string
	Ends         string
	ArchivedAt   *time.Time
	TimeZone     string
	RemindedFor  string      `bun:"reminded_for"`
	Role         spaces.Role `bun:",scanonly"`
}

func (r tripRow) domain() domain.Trip {
	return domain.Trip{ID: r.ID, Name: r.Name, Starts: r.Starts, Ends: r.Ends, TimeZone: r.TimeZone, ArchivedAt: r.ArchivedAt,
		Role: r.Role, Space: r.KipitidSpace}
}

type memberRow struct {
	bun.BaseModel `bun:"table:trip_members,alias:m"`

	TripID   string `bun:"trip_id,pk"`
	UserID   string `bun:"user_id,pk"`
	Role     spaces.Role
	Position int
}

// myTrips selects into rows the trips user is in, with their role.
func (s *Store) myTrips(rows any, user string) *bun.SelectQuery {
	return s.db.NewSelect().Model(rows).ColumnExpr("t.*, m.role").
		Join("JOIN trip_members AS m ON m.trip_id = t.id AND m.user_id = ?", user).Where("t.kind = ?", spaces.Trip)
}

func (s *Store) ListTrips(ctx context.Context, user string) ([]domain.Trip, error) {
	var rows []tripRow
	today := now().Format(time.DateOnly)
	err := s.myTrips(&rows, user).
		OrderExpr("CASE WHEN t.starts = '' THEN 1 WHEN t.ends >= ? THEN 0 ELSE 2 END", today).
		OrderExpr("CASE WHEN t.ends >= ? THEN t.starts END, t.starts DESC, t.id DESC", today).Scan(ctx)
	out := make([]domain.Trip, len(rows))
	for i, r := range rows {
		out[i] = r.domain()
	}
	return out, mapErr(err)
}

func (s *Store) GetTrip(ctx context.Context, user, id string) (domain.Trip, error) {
	var r tripRow
	err := s.myTrips(&r, user).Where("t.id = ?", id).Scan(ctx)
	return r.domain(), mapErr(err)
}

func (s *Store) TripOfSpace(ctx context.Context, user, space string) (domain.Trip, error) {
	var r tripRow
	err := s.myTrips(&r, user).Where("t.kipitid_space = ?", space).Scan(ctx)
	return r.domain(), mapErr(err)
}

func (s *Store) SetTimeZone(ctx context.Context, id, zone string) error {
	return affected(s.db.NewUpdate().Model((*tripRow)(nil)).Set("time_zone = ?", zone).Where("id = ?", id).Exec(ctx))
}

func (s *Store) OnKipitid(ctx context.Context, user string) (bool, error) {
	ok, err := s.db.NewSelect().Model((*identityRow)(nil)).Where("user_id = ? AND issuer NOT LIKE ?", user, keptIssuers).Exists(ctx)
	return ok, mapErr(err)
}

func members(ctx context.Context, db bun.IDB, trip string) ([]domain.Member, error) {
	var rows []struct {
		domain.Person
		Role spaces.Role
	}
	err := db.NewRaw(`SELECT u.id, u.name, u.picture, u.avatar_id, m.role FROM trip_members AS m JOIN users AS u ON u.id = m.user_id
		WHERE m.trip_id = ? ORDER BY m.position`, trip).Scan(ctx, &rows)
	out := make([]domain.Member, len(rows))
	for i, r := range rows {
		out[i] = domain.Member{Person: r.Person, Role: r.Role}
	}
	return out, mapErr(err)
}

// The store as spaces.Repo: each trip is a space, by its own id. The rules write those of the app alone through it, and
// SyncedSpaces the copies of kipitid's.

func (s *Store) GetSpace(ctx context.Context, id string) (spaces.Space, error) {
	return getSpace(ctx, s.db, id)
}

func getSpace(ctx context.Context, db bun.IDB, id string) (spaces.Space, error) {
	var r tripRow
	if err := db.NewSelect().Model(&r).Where("t.id = ?", id).Scan(ctx); err != nil {
		return spaces.Space{}, mapErr(err)
	}
	var ms []memberRow
	err := db.NewSelect().Model(&ms).Where("trip_id = ?", id).Order("position").Scan(ctx)
	out := spaces.Space{ID: r.ID, Name: r.Name, Kind: r.Kind, Starts: r.Starts, Ends: r.Ends, ArchivedAt: r.ArchivedAt}
	for _, m := range ms {
		out.Members = append(out.Members, spaces.Member{PersonID: m.UserID, Role: m.Role})
	}
	return out, mapErr(err)
}

func (s *Store) PutSpace(ctx context.Context, sp spaces.Space) error {
	return s.db.RunInTx(ctx, nil, func(ctx context.Context, tx bun.Tx) error { return putSpace(ctx, tx, sp, "") })
}

// putSpace writes the trip sp.ID, a copy of kipitid's space unless that is "". What only the app keeps of it stays.
func putSpace(ctx context.Context, tx bun.Tx, sp spaces.Space, kipitid string) error {
	r := tripRow{ID: sp.ID, KipitidSpace: kipitid, Name: sp.Name, Kind: sp.Kind, Starts: sp.Starts, Ends: sp.Ends, ArchivedAt: tsp(sp.ArchivedAt)}
	if _, err := tx.NewInsert().Model(&r).On("CONFLICT (id) DO UPDATE").
		Set("name = excluded.name, kind = excluded.kind, starts = excluded.starts, ends = excluded.ends, archived_at = excluded.archived_at").
		Exec(ctx); err != nil {
		return mapErr(err)
	}
	// Those who stay first: a trip of the app's own with nobody in it goes (trip_members_left).
	in := []string{}
	for i, m := range sp.Members {
		in = append(in, m.PersonID)
		if _, err := tx.NewInsert().Model(&memberRow{TripID: sp.ID, UserID: m.PersonID, Role: m.Role, Position: i}).
			On("CONFLICT (trip_id, user_id) DO UPDATE").Set("role = excluded.role, position = excluded.position").Exec(ctx); err != nil {
			return mapErr(err)
		}
	}
	_, err := tx.NewDelete().Model((*memberRow)(nil)).Where("trip_id = ? AND user_id NOT IN (?)", sp.ID, bun.List(in)).Exec(ctx)
	return mapErr(err)
}

// GetFriendship in a change reads through its transaction: the store has one connection.
type txKey struct{}

func (s *Store) ChangeSpace(ctx context.Context, id string, change func(context.Context, *spaces.Space) error) error {
	return s.db.RunInTx(ctx, nil, func(ctx context.Context, tx bun.Tx) error {
		sp, err := getSpace(ctx, tx, id)
		if err == nil {
			err = change(context.WithValue(ctx, txKey{}, tx), &sp)
		}
		if err != nil {
			return err
		}
		return putSpace(ctx, tx, sp, "")
	})
}

func (s *Store) DeleteSpace(ctx context.Context, id string) error {
	return affected(s.db.NewDelete().Model((*tripRow)(nil)).Where("id = ?", id).Exec(ctx))
}

// SyncedSpaces is the store as kipitid's sync writes its spaces: the ids are kipitid's, each trip has its own.
type SyncedSpaces struct{ *Store }

func (s SyncedSpaces) PutSpace(ctx context.Context, sp spaces.Space) error {
	return s.synced(ctx, func(ctx context.Context, tx bun.Tx) error {
		space := sp.ID
		var known []string
		if err := tx.NewSelect().Model((*tripRow)(nil)).Column("id").Where("kipitid_space = ?", space).Scan(ctx, &known); err != nil {
			return mapErr(err)
		}
		if sp.ID = ids.New(); len(known) > 0 {
			sp.ID = known[0]
		}
		return putSpace(ctx, tx, sp, space)
	})
}

func (s SyncedSpaces) EmptySpace(ctx context.Context, id string) error {
	return s.synced(ctx, func(ctx context.Context, tx bun.Tx) error {
		_, err := tx.NewDelete().Model((*memberRow)(nil)).Where("trip_id IN (SELECT id FROM trips WHERE kipitid_space = ?)", id).Exec(ctx)
		return mapErr(err)
	})
}

func (s SyncedSpaces) UnlinkSpace(ctx context.Context, id string) error {
	return s.synced(ctx, func(ctx context.Context, tx bun.Tx) error { return unlinkSpaces(ctx, tx, "kipitid_space = ?", id) })
}

// unlinkSpaces makes the trips where holds the app's own, with the members they have; one with nobody left goes.
func unlinkSpaces(ctx context.Context, tx bun.Tx, where string, args ...any) error {
	var unlinked []string
	if err := tx.NewUpdate().Model((*tripRow)(nil)).Set("kipitid_space = NULL").Where(where, args...).Returning("id").
		Scan(ctx, &unlinked); err != nil {
		return mapErr(err)
	}
	for _, id := range unlinked {
		if _, err := tx.NewRaw("DELETE FROM trips WHERE id = ? AND NOT EXISTS (SELECT 1 FROM trip_members WHERE trip_id = trips.id)", id).
			Exec(ctx); err != nil {
			return mapErr(err)
		}
		// In a restricted app the copy may have no owner: whoever joined first of those with the most to say is one now.
		if _, err := tx.NewRaw(`UPDATE trip_members SET role = 'owner' WHERE trip_id = ?0
			AND NOT EXISTS (SELECT 1 FROM trip_members WHERE trip_id = ?0 AND role = 'owner')
			AND user_id = (SELECT user_id FROM trip_members WHERE trip_id = ?0
				ORDER BY CASE role WHEN 'editor' THEN 0 ELSE 1 END, position LIMIT 1)`, id).Exec(ctx); err != nil {
			return mapErr(err)
		}
	}
	return nil
}

// moveTrips gives account the trips, to-dos and shown walks of person from, in the transaction deleting them.
func moveTrips(ctx context.Context, tx bun.Tx, from, to string) error {
	for _, q := range []string{
		"INSERT OR IGNORE INTO trip_members SELECT trip_id, ?0, role, position FROM trip_members WHERE user_id = ?1",
		"UPDATE todos SET person_id = ?0 WHERE person_id = ?1",
		"UPDATE trip_walks SET owner_id = ?0 WHERE owner_id = ?1",
	} {
		if _, err := tx.NewRaw(q, to, from).Exec(ctx); err != nil {
			return mapErr(err)
		}
	}
	return nil
}
