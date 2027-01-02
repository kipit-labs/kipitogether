package hikes

import (
	"context"
	"time"

	"github.com/kipit-labs/kipitid/social/spaces"

	"github.com/kipit-labs/kipitrip/internal/domain"
)

// maxWalks is how many walks a trip shows.
const maxWalks = 200

var (
	// ErrWalkDay is a walk of another day: it shows a place the trip has nothing to do with.
	ErrWalkDay   = domain.Coded(domain.ErrInvalid, "walk_not_during", "this hike wasn't during the trip")
	ErrFullWalks = domain.Coded(domain.ErrInvalid, "walks_full", "a trip shows at most 200 hikes")
)

// during is from the trip's first midnight to the one after its last day, where it is; not ok without dates.
func during(t domain.Trip) (from, to time.Time, ok bool) {
	from, err := time.ParseInLocation(time.DateOnly, t.Starts, t.Location())
	if err != nil {
		return from, to, false
	}
	to, err = time.ParseInLocation(time.DateOnly, t.Ends, t.Location())
	return from, to.AddDate(0, 0, 1), err == nil
}

// Show has everyone in the trip see a hike me recorded during it: where they were, at each time.
func (s *Service) Show(ctx context.Context, me, trip string, w domain.Walk) error {
	t, err := s.trips.GetTrip(ctx, me, trip)
	if err != nil {
		return err
	}
	if err := t.Can(spaces.Editor); err != nil {
		return err
	}
	if !named(w.ID, w.Name) || w.DistanceM < 0 || w.DurationS < 0 {
		return ErrHike
	}
	for _, seg := range w.Track {
		for _, p := range seg {
			if !onEarth(p[:]) {
				return ErrHike
			}
		}
	}
	if from, to, ok := during(t); !ok || w.StartedAt.Before(from) || !w.StartedAt.Before(to) {
		return ErrWalkDay
	}
	shown, err := s.walks.TripWalks(ctx, trip)
	if err != nil {
		return err
	}
	for _, o := range shown {
		if o.ID == w.ID && o.Owner != me {
			return domain.ErrForbidden
		}
	}
	if len(shown) >= maxWalks {
		return ErrFullWalks
	}
	w.Owner = me
	return s.walks.SaveWalk(ctx, trip, w)
}

// Walks are those shown to the trip, without their tracks.
func (s *Service) Walks(ctx context.Context, me, trip string) ([]domain.Walk, error) {
	if err := s.may(ctx, me, trip, spaces.Viewer); err != nil {
		return nil, err
	}
	return s.walks.TripWalks(ctx, trip)
}

func (s *Service) Walk(ctx context.Context, me, trip, id string) (domain.Walk, error) {
	if err := s.may(ctx, me, trip, spaces.Viewer); err != nil {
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
		if err := s.may(ctx, me, trip, spaces.Owner); err != nil {
			return err
		}
	}
	return s.walks.DeleteWalk(ctx, trip, id)
}
