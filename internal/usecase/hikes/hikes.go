// Package hikes puts hikes planned in kipitrek on the days of a trip, and shows it those its members recorded: copies, so
// everyone in the trip has them.
package hikes

import (
	"context"
	"reflect"

	"github.com/kipit-labs/kipitid/social/spaces"

	"github.com/kipit-labs/kipitogether/internal/domain"
	"github.com/kipit-labs/kipitogether/internal/usecase/plan"
)

// App is kipitrek.
type App interface {
	domain.HikesApp
	domain.WalksApp
}

type Service struct {
	trips domain.TripRepository
	repo  domain.HikeRepository
	walks domain.WalkRepository
	app   App // nil: not connected to kipitid
	save  func(ctx context.Context, me, trip, id string, in plan.EventEdit) (string, error)
}

func NewService(trips domain.TripRepository, repo domain.HikeRepository, walks domain.WalkRepository, app App, ps *plan.Service) *Service {
	return &Service{trips: trips, repo: repo, walks: walks, app: app, save: ps.SaveEvent}
}

// Planned are the person's own hikes they may put in the trip, nil when there is no kipitrek for them.
func (s *Service) Planned(ctx context.Context, as domain.Asker, trip string) (*domain.PlannedHikes, error) {
	if err := s.may(ctx, as, trip, spaces.Editor); err != nil || s.app == nil {
		return nil, err
	}
	return s.app.Planned(ctx, as)
}

// New is a hike of the person's to put on a day.
type New struct {
	Hike   string `json:"hike"`
	Day    int    `json:"day"`
	Starts string `json:"starts"`
	Ends   string `json:"ends"`
}

// Add puts it in the plan, for everyone in the trip to see. It returns its event's id.
func (s *Service) Add(ctx context.Context, as domain.Asker, trip string, in New) (string, error) {
	if err := s.may(ctx, as, trip, spaces.Editor); err != nil {
		return "", err
	}
	if s.app == nil {
		return "", domain.ErrNotFound
	}
	h, err := s.app.Hike(ctx, as, in.Hike)
	if err != nil {
		return "", err
	}
	h.Owner = as.User
	title := []rune(h.Name)
	return s.save(ctx, as.User, trip, "", plan.EventEdit{Day: in.Day, Title: string(title[:min(len(title), plan.MaxTitle)]),
		Starts: in.Starts, Ends: in.Ends, Hike: &h})
}

// Get is an event's hike with its track. Its owner brings it up to date by looking at it; when kipitrek doesn't answer, or
// no longer has it as planned, the copy stays as it is.
func (s *Service) Get(ctx context.Context, as domain.Asker, trip, event string) (domain.Hike, error) {
	if err := s.may(ctx, as, trip, spaces.Viewer); err != nil {
		return domain.Hike{}, err
	}
	h, err := s.repo.EventHike(ctx, trip, event)
	if err != nil || h.Owner != as.User || s.app == nil {
		return h, err
	}
	if now, err := s.app.Hike(ctx, as, h.ID); err == nil {
		now.Owner = h.Owner
		if !reflect.DeepEqual(now, h) {
			return now, s.repo.SetEventHike(ctx, trip, event, now)
		}
	}
	return h, nil
}

// GPX is an event's hike as a file for a watch or a phone, and what to call it.
func (s *Service) GPX(ctx context.Context, me, trip, event string) (name string, file []byte, err error) {
	if err := s.may(ctx, domain.Asker{User: me}, trip, spaces.Viewer); err != nil {
		return "", nil, err
	}
	h, err := s.repo.EventHike(ctx, trip, event)
	if err != nil {
		return "", nil, err
	}
	file, err = gpx(h)
	return h.Name, file, err
}

func (s *Service) may(ctx context.Context, as domain.Asker, trip string, least spaces.Role) error {
	t, err := s.trips.GetTrip(ctx, as.User, trip)
	if err != nil {
		return err
	}
	return t.Can(least)
}
