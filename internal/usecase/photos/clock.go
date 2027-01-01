package photos

import (
	"context"
	"fmt"
	"time"

	"github.com/kipit-labs/kipitid/social/spaces"

	"github.com/kipit-labs/kipitogether/internal/domain"
)

// maxShift is the most a clock is moved by, in minutes: a day, the other side of the world and more.
const maxShift = 24 * 60

const takenAt = "2006-01-02T15:04:05"

// SetClock moves the times of all of someone's photos of the trip, those to come too, by minutes from what their camera said.
// The person does, by their id at kipitid, or an owner of the trip. The photos stay as they are in kipitdocs.
func (s *Service) SetClock(ctx context.Context, as domain.Asker, trip, kipitid string, minutes int) error {
	if _, err := s.space(ctx, as, trip, spaces.Viewer); err != nil {
		return err
	}
	if minutes < -maxShift || minutes > maxShift {
		return fmt.Errorf("%w: a clock is moved by a day at most", domain.ErrInvalid)
	}
	me, err := s.subject(ctx, as.User)
	if err != nil && !domain.IsKind(err, domain.ErrNotFound) {
		return err
	}
	if me != kipitid || err != nil {
		if _, err := s.space(ctx, as, trip, spaces.Owner); err != nil {
			return err
		}
	}
	return s.clocks.SetPhotoClock(ctx, trip, kipitid, minutes)
}

// setRight moves the times of the photos of those whose clock was wrong.
func (s *Service) setRight(ctx context.Context, trip string, ps []domain.Photo) error {
	clocks, err := s.clocks.PhotoClocks(ctx, trip)
	if err != nil {
		return err
	}
	for i, p := range ps {
		if p.By == nil || clocks[p.By.Kipitid] == 0 {
			continue
		}
		at, err := time.Parse(takenAt, p.TakenAt)
		if err != nil { // "": it doesn't say
			continue
		}
		ps[i].Shift = clocks[p.By.Kipitid]
		ps[i].TakenAt = at.Add(time.Duration(ps[i].Shift) * time.Minute).Format(takenAt)
	}
	return nil
}

func (s *Service) one(ctx context.Context, trip string, p domain.Photo, err error) (domain.Photo, error) {
	if err != nil {
		return p, err
	}
	ps := []domain.Photo{p}
	err = s.setRight(ctx, trip, ps)
	return ps[0], err
}
