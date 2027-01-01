// Package photos shows a trip's photos, which are kipitdocs's, adds to them, and likes and deletes them.
package photos

import (
	"context"
	"io"

	"github.com/kipit-labs/kipitid/social/spaces"

	"github.com/kipit-labs/kipitogether/internal/domain"
)

type Service struct {
	trips  domain.TripRepository
	clocks domain.ClockRepository
	app    domain.PhotosApp // nil: not connected to kipitid
	// subject is the kipitid id of a person here.
	subject func(ctx context.Context, user string) (string, error)
}

func NewService(trips domain.TripRepository, clocks domain.ClockRepository, app domain.PhotosApp, subject func(ctx context.Context, user string) (string, error)) *Service {
	return &Service{trips: trips, clocks: clocks, app: app, subject: subject}
}

// Of are the trip's photos, nil when there are none to show: a trip of this app's own has none.
func (s *Service) Of(ctx context.Context, as domain.Asker, trip string) (*domain.Photos, error) {
	t, err := s.trips.GetTrip(ctx, as.User, trip)
	if err != nil || t.Space == "" || s.app == nil {
		return nil, err
	}
	ps, err := s.app.Photos(ctx, as, t.Space)
	if ps == nil || err != nil {
		return nil, err
	}
	if t.Can(spaces.Editor) != nil {
		ps.CanAdd, ps.Uploads = false, nil
	}
	return ps, s.setRight(ctx, trip, ps.Photos)
}

func (s *Service) Add(ctx context.Context, as domain.Asker, trip string, file io.Reader) (domain.Photo, error) {
	space, err := s.space(ctx, as, trip, spaces.Editor)
	if err != nil {
		return domain.Photo{}, err
	}
	p, err := s.app.AddPhoto(ctx, as, space, file)
	return s.one(ctx, trip, p, err)
}

// FromPaper makes a paper just added to the trip one of its photos.
func (s *Service) FromPaper(ctx context.Context, as domain.Asker, trip, paper string) (domain.Photo, error) {
	space, err := s.space(ctx, as, trip, spaces.Editor)
	if err != nil {
		return domain.Photo{}, err
	}
	p, err := s.app.PaperPhoto(ctx, as, space, paper)
	return s.one(ctx, trip, p, err)
}

// File is the photo as it came, or it small; the part of it the Range header part asks for, when it isn't "".
func (s *Service) File(ctx context.Context, as domain.Asker, trip, id string, small bool, part string) (domain.File, error) {
	space, err := s.space(ctx, as, trip, spaces.Viewer)
	if err != nil {
		return domain.File{}, err
	}
	return s.app.PhotoFile(ctx, as, space, id, small, part)
}

// Like has the person like the photo, or no more: everyone on the trip may.
func (s *Service) Like(ctx context.Context, as domain.Asker, trip, id string, like bool) error {
	space, err := s.space(ctx, as, trip, spaces.Viewer)
	if err != nil {
		return err
	}
	return s.app.LikePhoto(ctx, as, space, id, like)
}

// Delete deletes the photo for good: whoever added it does, or an owner of the trip, which kipitdocs checks.
func (s *Service) Delete(ctx context.Context, as domain.Asker, trip, id string) error {
	space, err := s.space(ctx, as, trip, spaces.Editor)
	if err != nil {
		return err
	}
	return s.app.DeletePhoto(ctx, as, space, id)
}

// space is where kipitdocs has the trip's photos, for a person with the role least in it.
func (s *Service) space(ctx context.Context, as domain.Asker, trip string, least spaces.Role) (string, error) {
	t, err := s.trip(ctx, as, trip, least)
	return t.Space, err
}

// trip is the trip, which kipitdocs has a space of.
func (s *Service) trip(ctx context.Context, as domain.Asker, trip string, least spaces.Role) (domain.Trip, error) {
	t, err := s.trips.GetTrip(ctx, as.User, trip)
	if err != nil {
		return t, err
	}
	if err := t.Can(least); err != nil {
		return t, err
	}
	if t.Space == "" || s.app == nil {
		return t, domain.ErrNotFound
	}
	return t, nil
}
