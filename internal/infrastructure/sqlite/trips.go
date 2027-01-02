package sqlite

import (
	"context"
	"time"

	"github.com/kipit-labs/kipitid/client/backend"
	"github.com/kipit-labs/kipitid/social/spaces"
	"github.com/uptrace/bun"

	"github.com/kipit-labs/kipitrip/internal/domain"
)

var (
	_ domain.TripRepository = (*Store)(nil)
	_ backend.Groups        = (*Store)(nil)
)

type tripRow struct {
	bun.BaseModel `bun:"table:groups,alias:t"`

	ID          string `bun:"id,pk"`
	Name        string
	Kind        spaces.Kind
	Starts      string
	Ends        string
	ArchivedAt  *time.Time
	TimeZone    string
	RemindedFor string      `bun:"reminded_for"`
	Role        spaces.Role `bun:",scanonly"`
}

func (r tripRow) domain() domain.Trip {
	return domain.Trip{ID: r.ID, Name: r.Name, Starts: r.Starts, Ends: r.Ends, TimeZone: r.TimeZone, ArchivedAt: r.ArchivedAt, Role: r.Role}
}

type memberRow struct {
	bun.BaseModel `bun:"table:group_members,alias:m"`

	GroupID  string `bun:"group_id,pk"`
	UserID   string `bun:"user_id,pk"`
	Role     spaces.Role
	Position int
}

// myTrips selects into rows the trips user is in, with their role.
func (s *Store) myTrips(rows any, user string) *bun.SelectQuery {
	return s.db.NewSelect().Model(rows).ColumnExpr("t.*, m.role").
		Join("JOIN group_members AS m ON m.group_id = t.id AND m.user_id = ?", user).Where("t.kind = ?", spaces.Trip)
}

func (s *Store) ListTrips(ctx context.Context, user string) ([]domain.Trip, error) {
	var rows []tripRow
	err := s.myTrips(&rows, user).Order("t.starts", "t.id").Scan(ctx)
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

func (s *Store) SetTimeZone(ctx context.Context, id, zone string) error {
	return affected(s.db.NewUpdate().Model((*tripRow)(nil)).Set("time_zone = ?", zone).Where("id = ?", id).Exec(ctx))
}

func members(ctx context.Context, db bun.IDB, trip string) ([]domain.Member, error) {
	var rows []struct {
		domain.Person
		Role spaces.Role
	}
	err := db.NewRaw(`SELECT u.id, u.name, m.role FROM group_members AS m JOIN users AS u ON u.id = m.user_id
		WHERE m.group_id = ? ORDER BY m.position`, trip).Scan(ctx, &rows)
	out := make([]domain.Member, len(rows))
	for i, r := range rows {
		out[i] = domain.Member{Person: r.Person, Role: r.Role}
	}
	return out, mapErr(err)
}

// The rest is what kipitid's sync writes: groups of every kind, as one may become a trip.

// PutGroup leaves what only the app keeps of it, and what those who stay have there.
func (s *Store) PutGroup(ctx context.Context, g spaces.Space) error {
	return s.db.RunInTx(ctx, nil, func(ctx context.Context, tx bun.Tx) error {
		r := tripRow{ID: g.ID, Name: g.Name, Kind: g.Kind, Starts: g.Starts, Ends: g.Ends}
		if g.ArchivedAt != nil {
			at := stamp(*g.ArchivedAt)
			r.ArchivedAt = &at
		}
		if _, err := tx.NewInsert().Model(&r).On("CONFLICT (id) DO UPDATE").
			Set("name = excluded.name, kind = excluded.kind, starts = excluded.starts, ends = excluded.ends, archived_at = excluded.archived_at").
			Exec(ctx); err != nil {
			return err
		}
		in := []string{}
		for i, m := range g.Members {
			in = append(in, m.PersonID)
			if _, err := tx.NewInsert().Model(&memberRow{GroupID: g.ID, UserID: m.PersonID, Role: m.Role, Position: i}).
				On("CONFLICT (group_id, user_id) DO UPDATE").Set("role = excluded.role, position = excluded.position").Exec(ctx); err != nil {
				return err
			}
		}
		_, err := tx.NewDelete().Model((*memberRow)(nil)).Where("group_id = ? AND user_id NOT IN (?)", g.ID, bun.List(in)).Exec(ctx)
		return err
	})
}

func (s *Store) EmptyGroup(ctx context.Context, id string) error {
	_, err := s.db.NewDelete().Model((*memberRow)(nil)).Where("group_id = ?", id).Exec(ctx)
	return err
}

func (s *Store) DeleteGroup(ctx context.Context, id string) error {
	_, err := s.db.NewDelete().Model((*tripRow)(nil)).Where("id = ?", id).Exec(ctx)
	return err
}

func (s *Store) Group(ctx context.Context, id string) (spaces.Space, error) {
	var r tripRow
	if err := s.db.NewSelect().Model(&r).Where("t.id = ?", id).Scan(ctx); err != nil {
		return spaces.Space{}, mapErr(err)
	}
	g := spaces.Space{ID: r.ID, Name: r.Name, Kind: r.Kind, Starts: r.Starts, Ends: r.Ends, ArchivedAt: r.ArchivedAt}
	err := s.db.NewRaw("SELECT user_id AS person_id, role FROM group_members WHERE group_id = ? ORDER BY position", id).Scan(ctx, &g.Members)
	return g, mapErr(err)
}
