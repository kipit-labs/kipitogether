package sqlite

import (
	"context"
	"encoding/json"

	"github.com/uptrace/bun"

	"github.com/kipit-labs/kipitogether/internal/domain"
)

var (
	_ domain.WalkRepository  = (*Store)(nil)
	_ domain.ClockRepository = (*Store)(nil)
)

type walkRow struct {
	bun.BaseModel `bun:"table:trip_walks,alias:w"`

	TripID  string `bun:"trip_id,pk"`
	WalkID  string `bun:"walk_id,pk"`
	OwnerID string
	Walk    string
	Track   string
}

// domain is the walk, without its track when it wasn't read.
func (r walkRow) domain() (w domain.Walk, err error) {
	if err := json.Unmarshal([]byte(r.Walk), &w); err != nil {
		return w, err
	}
	w.Owner = r.OwnerID
	if r.Track != "" {
		err = json.Unmarshal([]byte(r.Track), &w.Track)
	}
	return w, err
}

func (s *Store) TripWalks(ctx context.Context, trip string) ([]domain.Walk, error) {
	var rows []walkRow
	if err := s.db.NewSelect().Model(&rows).Column("trip_id", "walk_id", "owner_id", "walk").Where("trip_id = ?", trip).
		OrderExpr("walk ->> 'startedAt', walk_id").Scan(ctx); err != nil {
		return nil, err
	}
	out := make([]domain.Walk, len(rows))
	for i, r := range rows {
		var err error
		if out[i], err = r.domain(); err != nil {
			return nil, err
		}
	}
	return out, nil
}

func (s *Store) TripWalk(ctx context.Context, trip, id string) (domain.Walk, error) {
	r := walkRow{TripID: trip, WalkID: id}
	if err := s.db.NewSelect().Model(&r).WherePK().Scan(ctx); err != nil {
		return domain.Walk{}, mapErr(err)
	}
	return r.domain()
}

func (s *Store) SaveWalk(ctx context.Context, trip string, w domain.Walk) error {
	track, err := json.Marshal(w.Track)
	if err != nil {
		return err
	}
	r := walkRow{TripID: trip, WalkID: w.ID, OwnerID: w.Owner, Track: string(track)}
	w.Track, w.Owner = nil, ""
	raw, err := json.Marshal(w)
	if err != nil {
		return err
	}
	r.Walk = string(raw)
	_, err = s.db.NewInsert().Model(&r).On("CONFLICT (trip_id, walk_id) DO UPDATE").
		Set("owner_id = EXCLUDED.owner_id, walk = EXCLUDED.walk, track = EXCLUDED.track").Exec(ctx)
	return mapErr(err)
}

func (s *Store) DeleteWalk(ctx context.Context, trip, id string) error {
	r := walkRow{TripID: trip, WalkID: id}
	return affected(s.db.NewDelete().Model(&r).WherePK().Exec(ctx))
}

type clockRow struct {
	bun.BaseModel `bun:"table:photo_clocks,alias:c"`

	TripID  string `bun:"trip_id,pk"`
	Kipitid string `bun:"kipitid,pk"`
	Minutes int
}

func (s *Store) PhotoClocks(ctx context.Context, trip string) (map[string]int, error) {
	var rows []clockRow
	if err := s.db.NewSelect().Model(&rows).Where("trip_id = ?", trip).Scan(ctx); err != nil {
		return nil, err
	}
	out := make(map[string]int, len(rows))
	for _, r := range rows {
		out[r.Kipitid] = r.Minutes
	}
	return out, nil
}

func (s *Store) SetPhotoClock(ctx context.Context, trip, kipitid string, minutes int) error {
	r := clockRow{TripID: trip, Kipitid: kipitid, Minutes: minutes}
	if minutes == 0 {
		_, err := s.db.NewDelete().Model(&r).WherePK().Exec(ctx)
		return err
	}
	_, err := s.db.NewInsert().Model(&r).On("CONFLICT (trip_id, kipitid) DO UPDATE").Set("minutes = EXCLUDED.minutes").Exec(ctx)
	return mapErr(err)
}
