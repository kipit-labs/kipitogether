package hikes

import (
	"context"
	"time"

	"github.com/kipit-labs/kipitid/social/spaces"

	"github.com/kipit-labs/kipitogether/internal/domain"
)

// Mine are the hikes the person recorded in kipitrek during the trip, which they may show it: nil when there is no
// kipitrek for them, or no dates yet.
func (s *Service) Mine(ctx context.Context, as domain.Asker, trip string) ([]domain.Walk, error) {
	t, err := s.trips.GetTrip(ctx, as.User, trip)
	if err != nil {
		return nil, err
	}
	if err := t.Can(spaces.Editor); err != nil {
		return nil, err
	}
	from, to, ok := during(t)
	if s.app == nil || !ok {
		return nil, nil
	}
	return s.app.Walks(ctx, as, from, to)
}

// during is from the trip's first midnight to the one after its last day, where it is; not ok without dates.
func during(t domain.Trip) (from, to time.Time, ok bool) {
	from, err := time.ParseInLocation(time.DateOnly, t.Starts, t.Location())
	if err != nil {
		return from, to, false
	}
	to, err = time.ParseInLocation(time.DateOnly, t.Ends, t.Location())
	return from, to.AddDate(0, 0, 1), err == nil
}

// Show has everyone in the trip see a hike the person recorded during it: where they were, at each time.
func (s *Service) Show(ctx context.Context, as domain.Asker, trip, id string) error {
	t, err := s.trips.GetTrip(ctx, as.User, trip)
	if err != nil {
		return err
	}
	if err := t.Can(spaces.Editor); err != nil {
		return err
	}
	if s.app == nil {
		return domain.ErrNotFound
	}
	w, err := s.app.Walk(ctx, as, id)
	if err != nil {
		return err
	}
	// Only what Mine offers: another day's shows a place the trip has nothing to do with.
	if from, to, ok := during(t); !ok || w.StartedAt.Before(from) || !w.StartedAt.Before(to) {
		return domain.ErrNotFound
	}
	w.Owner = as.User
	return s.walks.SaveWalk(ctx, trip, w)
}

// Walks are those shown to the trip, without their tracks.
func (s *Service) Walks(ctx context.Context, me, trip string) ([]domain.Walk, error) {
	if err := s.may(ctx, domain.Asker{User: me}, trip, spaces.Viewer); err != nil {
		return nil, err
	}
	return s.walks.TripWalks(ctx, trip)
}

func (s *Service) Walk(ctx context.Context, me, trip, id string) (domain.Walk, error) {
	if err := s.may(ctx, domain.Asker{User: me}, trip, spaces.Viewer); err != nil {
		return domain.Walk{}, err
	}
	return s.walks.TripWalk(ctx, trip, id)
}

// Hide takes a walk out of the trip: whoever recorded it does, whatever their role now, or an owner of the trip.
func (s *Service) Hide(ctx context.Context, me, trip, id string) error {
	w, err := s.Walk(ctx, me, trip, id)
	if err != nil {
		return err
	}
	if w.Owner != me {
		if err := s.may(ctx, domain.Asker{User: me}, trip, spaces.Owner); err != nil {
			return err
		}
	}
	return s.walks.DeleteWalk(ctx, trip, id)
}
