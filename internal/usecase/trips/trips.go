// Package trips holds the trips people share: each is a space, kipitid's when its owner's account is linked there, else the
// app's own. The rules of who may do what to it are the spaces package's either way.
package trips

import (
	"context"
	"time"

	"github.com/kipit-labs/kipitid/social/spaces"

	"github.com/kipit-labs/kipitogether/internal/domain"
)

var (
	ErrTimeZone = domain.Coded(domain.ErrInvalid, "invalid_time_zone", "not a time zone")
	// ErrOnItsWay is a trip kipitid made and the app couldn't pull yet: its next sync brings it.
	ErrOnItsWay = domain.Coded(domain.ErrUnavailable, "trip_on_its_way", "the trip is made: it shows here in a few minutes")
)

// Spaces acts on spaces: spaces.Service on the app's own store, or client.Spaces at kipitid.
type Spaces interface {
	Create(ctx context.Context, by string, sp spaces.Space) (string, error)
	Edit(ctx context.Context, by, id string, c spaces.Change) error
	SetMember(ctx context.Context, by, id, person string, role spaces.Role) error
	RemoveMember(ctx context.Context, by, id, person string) error
	Delete(ctx context.Context, by, id string) error
}

type Service struct {
	repo domain.TripRepository
	// own acts on the app's own trips, kipitid (nil when not connected) on its.
	own, kipitid Spaces
	// drop deletes a trip here, once its space is no more.
	drop func(ctx context.Context, id string) error
}

func NewService(repo domain.TripRepository, own, kipitid Spaces, drop func(ctx context.Context, id string) error) *Service {
	return &Service{repo: repo, own: own, kipitid: kipitid, drop: drop}
}

// spaceOf is what acts on t's space, and its id there.
func (s *Service) spaceOf(t domain.Trip) (Spaces, string) {
	if t.Space != "" && s.kipitid != nil {
		return s.kipitid, t.Space
	}
	return s.own, t.ID
}

func (s *Service) List(ctx context.Context, me string) ([]domain.Trip, error) {
	return s.repo.ListTrips(ctx, me)
}

func (s *Service) Plan(ctx context.Context, me, id string) (domain.Plan, error) {
	return s.repo.GetPlan(ctx, me, id)
}

// New is what a trip is made with.
type New struct{ Name, Starts, Ends, TimeZone string }

func (s *Service) Create(ctx context.Context, me string, n New) (domain.Trip, error) {
	if !validZone(n.TimeZone) {
		return domain.Trip{}, ErrTimeZone
	}
	sp := spaces.Space{Name: n.Name, Kind: spaces.Trip, Starts: n.Starts, Ends: n.Ends}
	there, err := s.repo.OnKipitid(ctx, me)
	if err != nil {
		return domain.Trip{}, err
	}
	var t domain.Trip
	if there && s.kipitid != nil {
		space, err := s.kipitid.Create(ctx, me, sp)
		if err != nil {
			return domain.Trip{}, err
		}
		if t, err = s.repo.TripOfSpace(ctx, me, space); domain.IsKind(err, domain.ErrNotFound) {
			return domain.Trip{}, ErrOnItsWay
		} else if err != nil {
			return domain.Trip{}, err
		}
	} else {
		id, err := s.own.Create(ctx, me, sp)
		if err != nil {
			return domain.Trip{}, err
		}
		if t, err = s.repo.GetTrip(ctx, me, id); err != nil {
			return domain.Trip{}, err
		}
	}
	t.TimeZone = n.TimeZone
	return t, s.repo.SetTimeZone(ctx, t.ID, n.TimeZone)
}

// Change is what Edit changes of a trip: the fields that are set.
type Change struct {
	Name, Starts, Ends, TimeZone *string
	Archived                     *bool
}

// Edit has an editor change the dates and the time zone, an owner the rest too.
func (s *Service) Edit(ctx context.Context, me, id string, c Change) error {
	t, err := s.repo.GetTrip(ctx, me, id)
	if err != nil {
		return err
	}
	if c.TimeZone != nil {
		if err := t.Can(spaces.Editor); err != nil {
			return err
		}
		if !validZone(*c.TimeZone) {
			return ErrTimeZone
		}
	}
	if c.Name != nil || c.Starts != nil || c.Ends != nil || c.Archived != nil {
		at, space := s.spaceOf(t)
		if err := at.Edit(ctx, me, space, spaces.Change{Name: c.Name, Starts: c.Starts, Ends: c.Ends, Archived: c.Archived}); err != nil {
			return err
		}
	}
	if c.TimeZone != nil {
		return s.repo.SetTimeZone(ctx, id, *c.TimeZone)
	}
	return nil
}

// Delete deletes the trip for everyone. Made at kipitid, its space goes from every app, each keeping its own part of it.
func (s *Service) Delete(ctx context.Context, me, id string) error {
	t, err := s.repo.GetTrip(ctx, me, id)
	if err != nil {
		return err
	}
	at, space := s.spaceOf(t)
	if err := at.Delete(ctx, me, space); err != nil {
		return err
	}
	if err := s.drop(ctx, id); !domain.IsKind(err, domain.ErrNotFound) {
		return err
	}
	return nil
}

func (s *Service) SetMember(ctx context.Context, me, id, person string, role spaces.Role) error {
	t, err := s.repo.GetTrip(ctx, me, id)
	if err != nil {
		return err
	}
	at, space := s.spaceOf(t)
	err = at.SetMember(ctx, me, space, person, role)
	if domain.IsKind(err, domain.ErrNotFound) { // someone with no account at kipitid: as any stranger
		return spaces.ErrNotFriend
	}
	return err
}

// RemoveMember has an owner take anyone out, and anyone leave.
func (s *Service) RemoveMember(ctx context.Context, me, id, person string) error {
	t, err := s.repo.GetTrip(ctx, me, id)
	if err != nil {
		return err
	}
	at, space := s.spaceOf(t)
	return at.RemoveMember(ctx, me, space, person)
}

// validZone is whether zone is an IANA name, or "". "Local" is Go's name for the server's own.
func validZone(zone string) bool {
	_, err := time.LoadLocation(zone)
	return err == nil && zone != "Local"
}
