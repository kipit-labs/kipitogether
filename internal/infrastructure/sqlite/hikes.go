package sqlite

import (
	"context"
	"encoding/json"

	"github.com/uptrace/bun"

	"github.com/kipit-labs/kipitogether/internal/domain"
)

var _ domain.HikeRepository = (*Store)(nil)

type hikeRow struct {
	bun.BaseModel `bun:"table:event_hikes,alias:h"`

	EventID string `bun:"event_id,pk"`
	OwnerID string
	Hike    string
	Track   string
}

func hikeRowOf(event string, h domain.Hike) (hikeRow, error) {
	track, err := json.Marshal(h.Track)
	if err != nil {
		return hikeRow{}, err
	}
	r := hikeRow{EventID: event, OwnerID: h.Owner, Track: string(track)}
	h.Track, h.Owner = nil, ""
	raw, err := json.Marshal(h)
	r.Hike = string(raw)
	return r, err
}

// domain is the hike, without its track when it wasn't read.
func (r hikeRow) domain() (h domain.Hike, err error) {
	if err := json.Unmarshal([]byte(r.Hike), &h); err != nil {
		return h, err
	}
	h.Owner = r.OwnerID
	if r.Track != "" {
		err = json.Unmarshal([]byte(r.Track), &h.Track)
	}
	return h, err
}

func addHike(ctx context.Context, tx bun.Tx, e domain.Event) error {
	if e.Hike == nil {
		return nil
	}
	r, err := hikeRowOf(e.ID, *e.Hike)
	if err != nil {
		return err
	}
	_, err = tx.NewInsert().Model(&r).Exec(ctx)
	return mapErr(err)
}

// readHikes are the hikes of a trip's events, by event, without their tracks.
func readHikes(ctx context.Context, tx bun.Tx, trip string) (map[string]*domain.Hike, error) {
	var rows []hikeRow
	if err := tx.NewSelect().Model(&rows).Column("event_id", "owner_id", "hike").
		Where("event_id IN (SELECT id FROM events WHERE trip_id = ?)", trip).Scan(ctx); err != nil {
		return nil, err
	}
	out := map[string]*domain.Hike{}
	for _, r := range rows {
		h, err := r.domain()
		if err != nil {
			return nil, err
		}
		out[r.EventID] = &h
	}
	return out, nil
}

const ofTrip = "event_id = ? AND event_id IN (SELECT id FROM events WHERE trip_id = ?)"

func (s *Store) EventHike(ctx context.Context, trip, event string) (domain.Hike, error) {
	var r hikeRow
	if err := s.db.NewSelect().Model(&r).Where(ofTrip, event, trip).Scan(ctx); err != nil {
		return domain.Hike{}, mapErr(err)
	}
	return r.domain()
}

func (s *Store) SetEventHike(ctx context.Context, trip, event string, h domain.Hike) error {
	r, err := hikeRowOf(event, h)
	if err != nil {
		return err
	}
	return affected(s.db.NewUpdate().Model(&r).Column("hike", "track").Where(ofTrip, event, trip).Exec(ctx))
}
