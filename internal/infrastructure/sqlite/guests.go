package sqlite

import (
	"context"
	"time"

	"github.com/uptrace/bun"

	"github.com/kipit-labs/kipitrip/internal/domain"
)

var _ domain.GuestRepository = (*Store)(nil)

type guestRow struct {
	bun.BaseModel `bun:"table:guests,alias:g"`

	ID        string `bun:"id,pk"`
	GroupID   string
	Name      string
	TokenHash string
	MadeAt    time.Time
	SeenAt    *time.Time
	CreatedBy string `bun:",nullzero"`
	By        string `bun:"by,scanonly"`
}

func (r guestRow) domain(t domain.Trip) domain.Guest {
	return domain.Guest{ID: r.ID, Name: r.Name, Until: domain.GuestUntil(t, r.MadeAt), SeenAt: r.SeenAt, MadeAt: r.MadeAt, By: r.By}
}

func readGuests(ctx context.Context, tx bun.Tx, p *domain.Plan) error {
	var rows []guestRow
	err := tx.NewSelect().Model(&rows).Where("group_id = ?", p.ID).Order("id").Scan(ctx)
	for _, r := range rows {
		p.Guests = append(p.Guests, r.domain(p.Trip))
	}
	return err
}

func (s *Store) AddGuest(ctx context.Context, trip, user string, g domain.Guest, hash string) error {
	_, err := s.db.NewInsert().Model(&guestRow{ID: g.ID, GroupID: trip, Name: g.Name, TokenHash: hash, MadeAt: stamp(g.MadeAt), CreatedBy: user}).Exec(ctx)
	return mapErr(err)
}

func (s *Store) SetGuestLink(ctx context.Context, trip, id, hash string, made time.Time) error {
	return affected(s.db.NewUpdate().Model((*guestRow)(nil)).Set("token_hash = ?, made_at = ?", hash, stamp(made)).
		Where("id = ? AND group_id = ?", id, trip).Exec(ctx))
}

func (s *Store) RemoveGuest(ctx context.Context, trip, id string) error {
	return affected(s.db.NewDelete().Model((*guestRow)(nil)).Where("id = ? AND group_id = ?", id, trip).Exec(ctx))
}

func (s *Store) GuestOf(ctx context.Context, hash string) (domain.Guest, domain.Plan, error) {
	var g guestRow
	// A group emptied at kipitid stays here with no one in it: nobody could take the guest out.
	if err := s.db.NewSelect().Model(&g).ColumnExpr("g.*, coalesce(u.name, '') AS by").Join("LEFT JOIN users AS u ON u.id = g.created_by").
		Where("g.token_hash = ? AND EXISTS (SELECT 1 FROM group_members WHERE group_id = g.group_id)", hash).Scan(ctx); err != nil {
		return domain.Guest{}, domain.Plan{}, mapErr(err)
	}
	var t tripRow
	if err := s.db.NewSelect().Model(&t).Where("t.id = ?", g.GroupID).Scan(ctx); err != nil {
		return domain.Guest{}, domain.Plan{}, mapErr(err)
	}
	p, err := s.planOf(ctx, t.domain())
	return g.domain(p.Trip), p, err
}

func (s *Store) SetGuestSeen(ctx context.Context, id string, at time.Time) error {
	return affected(s.db.NewUpdate().Model((*guestRow)(nil)).Set("seen_at = ?", stamp(at)).Where("id = ?", id).Exec(ctx))
}

func (s *Store) GuestVoteEvent(ctx context.Context, trip, id, guest string, want bool) error {
	return s.voteEvent(ctx, guestVoters, trip, id, guest, want)
}

func (s *Store) GuestAnswerPoll(ctx context.Context, trip, id, guest string, answers map[string]domain.Answer) error {
	return s.answerPoll(ctx, guestVoters, trip, id, guest, answers)
}

// isGuest is whether who is a guest of the trip, not a member.
func isGuest(ctx context.Context, tx bun.Tx, trip, who string) (bool, error) {
	there, err := tx.NewSelect().Model((*guestRow)(nil)).Where("id = ? AND group_id = ?", who, trip).Exists(ctx)
	return there, mapErr(err)
}
