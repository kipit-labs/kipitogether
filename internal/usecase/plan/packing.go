package plan

import (
	"context"
	"errors"
	"slices"

	"github.com/kipit-labs/kipitid/social/spaces"

	"github.com/kipit-labs/kipitrip/internal/domain"
	"github.com/kipit-labs/kipitrip/internal/ids"
)

var (
	ErrTaken     = domain.Coded(domain.ErrConflict, "thing_taken", "someone else brings it already")
	ErrNotShared = domain.Coded(domain.ErrInvalid, "thing_not_shared", "everyone brings their own")
	ErrNobody    = domain.Coded(domain.ErrInvalid, "thing_nobody", "nobody brings it yet")
)

// AddThing adds something to bring, one for the group when shared, else one each. It returns its id.
func (s *Service) AddThing(ctx context.Context, me, trip, text string, shared bool) (string, error) {
	p, err := s.plan(ctx, me, trip, spaces.Editor)
	if err != nil {
		return "", err
	}
	t := domain.Thing{ID: ids.New(), Shared: shared}
	if t.Text, err = title(text); err != nil {
		return "", err
	}
	if len(p.Packing) >= maxItems {
		return "", ErrFull
	}
	return t.ID, s.packing.AddThing(ctx, trip, t)
}

func (s *Service) DeleteThing(ctx context.Context, me, trip, id string) error {
	if err := s.may(ctx, me, trip, spaces.Editor); err != nil {
		return err
	}
	return s.packing.DeleteThing(ctx, trip, id)
}

// GiveThing has an editor say who brings what is shared, "" for nobody.
func (s *Service) GiveThing(ctx context.Context, me, trip, id, person string) error {
	p, err := s.plan(ctx, me, trip, spaces.Editor)
	if err != nil {
		return err
	}
	if t, err := thing(p, id); err != nil {
		return err
	} else if !t.Shared {
		return ErrNotShared
	}
	if person != "" && !isMember(p, person) && !isGuest(p, person) {
		return ErrPerson
	}
	return s.packing.SetThingPerson(ctx, trip, id, person)
}

// BringThing has me bring what nobody does yet, or no more: a viewer too.
func (s *Service) BringThing(ctx context.Context, me, trip, id string, mine bool) error {
	p, err := s.plan(ctx, me, trip, spaces.Viewer)
	if err != nil {
		return err
	}
	return Bring(ctx, s.packing, p, id, me, mine)
}

// PackThing says it is in me's bag, or no more. An editor says it too of what is shared and someone else brings.
func (s *Service) PackThing(ctx context.Context, me, trip, id string, packed bool) error {
	p, err := s.plan(ctx, me, trip, spaces.Viewer)
	if err != nil {
		return err
	}
	return Pack(ctx, s.packing, p, id, me, p.Can(spaces.Editor), packed)
}

// Bring has who, a member or a guest of p, bring what nobody does yet, or no more.
func Bring(ctx context.Context, repo domain.PackingRepository, p domain.Plan, id, who string, mine bool) error {
	t, err := thing(p, id)
	switch {
	case err != nil:
		return err
	case !t.Shared:
		return ErrNotShared
	case mine == (t.Person == who): // as it is
		return nil
	case !mine:
		return repo.SetThingPerson(ctx, p.ID, id, "")
	}
	if err := repo.TakeThing(ctx, p.ID, id, who); errors.Is(err, domain.ErrConflict) {
		return ErrTaken
	} else if err != nil {
		return err
	}
	return nil
}

// Pack says it is in who's bag, or no more; others is nil when they may say it of what someone else brings.
func Pack(ctx context.Context, repo domain.PackingRepository, p domain.Plan, id, who string, others error, packed bool) error {
	t, err := thing(p, id)
	if err != nil {
		return err
	}
	if t.Shared && t.Person != who {
		if t.Person == "" {
			return ErrNobody
		}
		if others != nil {
			return others
		}
		who = t.Person
	}
	return repo.SetPacked(ctx, p.ID, id, who, packed)
}

func thing(p domain.Plan, id string) (domain.Thing, error) {
	i := slices.IndexFunc(p.Packing, func(t domain.Thing) bool { return t.ID == id })
	if i < 0 {
		return domain.Thing{}, domain.ErrNotFound
	}
	return p.Packing[i], nil
}
