// Package trips reads the trips people are in, which are kipitid's groups, and keeps what it doesn't know of them: the time
// zone, and how far off people's cameras were.
package trips

import (
	"context"
	"time"

	"github.com/kipit-labs/kipitid/social/spaces"

	"github.com/kipit-labs/kipitrip/internal/domain"
)

const maxID = 64

// maxClock is the most a camera is off by, in minutes: a day, the other side of the world and more.
const maxClock = 24 * 60

var (
	ErrTimeZone = domain.Coded(domain.ErrInvalid, "invalid_time_zone", "not a time zone")
	ErrClock    = domain.Coded(domain.ErrInvalid, "invalid_clock", "a camera is off by a day at most")
)

type Service struct {
	repo   domain.TripRepository
	clocks domain.ClockRepository
}

func NewService(repo domain.TripRepository, clocks domain.ClockRepository) *Service {
	return &Service{repo: repo, clocks: clocks}
}

func (s *Service) Plan(ctx context.Context, me, id string) (domain.Plan, error) {
	return s.repo.GetPlan(ctx, me, id)
}

// SetTimeZone has an editor say where the trip is, by the IANA name, "" for nowhere.
func (s *Service) SetTimeZone(ctx context.Context, me, id, zone string) error {
	t, err := s.repo.GetTrip(ctx, me, id)
	if err != nil {
		return err
	}
	if err := t.Can(spaces.Editor); err != nil {
		return err
	}
	if _, err := time.LoadLocation(zone); err != nil || zone == "Local" { // Go's name for the server's own
		return ErrTimeZone
	}
	return s.repo.SetTimeZone(ctx, id, zone)
}

// PhotoClocks are how many minutes to add to the times of each person's photos.
func (s *Service) PhotoClocks(ctx context.Context, me, id string) (map[string]int, error) {
	if _, err := s.repo.GetTrip(ctx, me, id); err != nil {
		return nil, err
	}
	return s.clocks.PhotoClocks(ctx, id)
}

// SetPhotoClock has someone say it of their own camera, for the photos to come too, or an owner of anyone's: who left has
// photos there still.
func (s *Service) SetPhotoClock(ctx context.Context, me, id, person string, minutes int) error {
	t, err := s.repo.GetTrip(ctx, me, id)
	if err != nil {
		return err
	}
	if person != me {
		if err := t.Can(spaces.Owner); err != nil {
			return err
		}
	}
	if len(person) > maxID {
		return domain.ErrNotFound
	}
	if minutes < -maxClock || minutes > maxClock {
		return ErrClock
	}
	return s.clocks.SetPhotoClock(ctx, id, person, minutes)
}
