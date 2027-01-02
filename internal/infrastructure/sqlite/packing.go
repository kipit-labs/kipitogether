package sqlite

import (
	"context"
	"errors"

	"github.com/uptrace/bun"

	"github.com/kipit-labs/kipitrip/internal/domain"
)

var _ domain.PackingRepository = (*Store)(nil)

type thingRow struct {
	bun.BaseModel `bun:"table:packing,alias:thing"`

	ID       string `bun:"id,pk"`
	GroupID  string
	Text     string
	Shared   bool
	PersonID string `bun:",nullzero"`
	GuestID  string `bun:",nullzero"`
}

// brought is whether someone still on the trip brings it: who left may come back, and brings nothing until then.
const brought = `(guest_id IS NOT NULL OR person_id IN (SELECT user_id FROM group_members WHERE group_id = thing.group_id))`

func readPacking(ctx context.Context, tx bun.Tx, p *domain.Plan) error {
	if err := tx.NewRaw(`SELECT id, text, shared, CASE WHEN `+brought+` THEN coalesce(guest_id, person_id) ELSE '' END AS person
		FROM packing AS thing WHERE group_id = ? ORDER BY id`, p.ID).Scan(ctx, &p.Packing); err != nil {
		return err
	}
	var packed []struct{ ThingID, Who string }
	if err := tx.NewRaw(`SELECT b.thing_id, b.user_id AS who FROM packed AS b JOIN packing AS t ON t.id = b.thing_id
			JOIN group_members AS m ON m.group_id = t.group_id AND m.user_id = b.user_id WHERE t.group_id = ?0
		UNION ALL SELECT b.thing_id, b.guest_id FROM guest_packed AS b JOIN guests AS g ON g.id = b.guest_id WHERE g.group_id = ?0`, p.ID).
		Scan(ctx, &packed); err != nil {
		return err
	}
	by := map[string][]string{}
	for _, b := range packed {
		by[b.ThingID] = append(by[b.ThingID], b.Who)
	}
	for i := range p.Packing {
		p.Packing[i].Packed = append([]string{}, by[p.Packing[i].ID]...)
	}
	return nil
}

func addThing(ctx context.Context, db bun.IDB, trip string, t domain.Thing) error {
	_, err := db.NewInsert().Model(&thingRow{ID: t.ID, GroupID: trip, Text: t.Text, Shared: t.Shared}).Exec(ctx)
	return mapErr(err)
}

func (s *Store) AddThing(ctx context.Context, trip string, t domain.Thing) error {
	return addThing(ctx, s.db, trip, t)
}

func (s *Store) DeleteThing(ctx context.Context, trip, id string) error {
	return affected(s.db.NewDelete().Model((*thingRow)(nil)).Where("id = ? AND group_id = ?", id, trip).Exec(ctx))
}

func (s *Store) SetThingPerson(ctx context.Context, trip, id, who string) error {
	return s.bring(ctx, trip, id, who, "TRUE")
}

func (s *Store) TakeThing(ctx context.Context, trip, id, who string) error {
	err := s.bring(ctx, trip, id, who, brought+" IS NOT TRUE")
	if errors.Is(err, domain.ErrNotFound) {
		return domain.ErrConflict
	}
	return err
}

// bring has who bring what is shared, where the condition holds.
func (s *Store) bring(ctx context.Context, trip, id, who, where string) error {
	return s.db.RunInTx(ctx, nil, func(ctx context.Context, tx bun.Tx) error {
		guest, err := isGuest(ctx, tx, trip, who)
		if err != nil {
			return err
		}
		r := thingRow{ID: id}
		if guest {
			r.GuestID = who
		} else {
			r.PersonID = who
		}
		if err := affected(tx.NewUpdate().Model(&r).Column("person_id", "guest_id").Where("id = ? AND group_id = ? AND shared = 1", id, trip).
			Where(where).Exec(ctx)); err != nil {
			return err
		}
		for _, table := range []string{"packed", "guest_packed"} {
			if _, err := tx.NewDelete().Table(table).Where("thing_id = ?", id).Exec(ctx); err != nil {
				return mapErr(err)
			}
		}
		return nil
	})
}

func (s *Store) SetPacked(ctx context.Context, trip, id, who string, packed bool) error {
	return s.db.RunInTx(ctx, nil, func(ctx context.Context, tx bun.Tx) error {
		if there, err := tx.NewSelect().Model((*thingRow)(nil)).Where("id = ? AND group_id = ?", id, trip).Exists(ctx); err != nil {
			return mapErr(err)
		} else if !there {
			return domain.ErrNotFound
		}
		guest, err := isGuest(ctx, tx, trip, who)
		if err != nil {
			return err
		}
		table, column := bun.Ident("packed"), bun.Ident("user_id")
		if guest {
			table, column = "guest_packed", "guest_id"
		}
		q := "DELETE FROM ?0 WHERE thing_id = ?2 AND ?1 = ?3"
		if packed {
			q = "INSERT OR IGNORE INTO ?0 (thing_id, ?1) VALUES (?2, ?3)"
		}
		_, err = tx.NewRaw(q, table, column, id, who).Exec(ctx)
		return mapErr(err)
	})
}
