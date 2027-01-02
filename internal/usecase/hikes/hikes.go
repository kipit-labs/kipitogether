// Package hikes puts hikes planned in kipitrek on the days of a trip, and shows it those its members recorded: copies that
// whose hikes they are send, so everyone in the trip has them.
package hikes

import (
	"context"
	"math"
	"unicode/utf8"

	"github.com/kipit-labs/kipitid/social/spaces"

	"github.com/kipit-labs/kipitrip/internal/domain"
	"github.com/kipit-labs/kipitrip/internal/usecase/plan"
)

const (
	maxID   = 64
	maxName = 200
)

// ErrHike is a copy no kipitrek sends.
var ErrHike = domain.Coded(domain.ErrInvalid, "invalid_hike", "this isn't a hike of kipitrek's")

type Service struct {
	trips domain.TripRepository
	repo  domain.HikeRepository
	walks domain.WalkRepository
	save  func(ctx context.Context, me, trip, id string, in plan.EventEdit) (string, error)
}

func NewService(trips domain.TripRepository, repo domain.HikeRepository, walks domain.WalkRepository, ps *plan.Service) *Service {
	return &Service{trips: trips, repo: repo, walks: walks, save: ps.SaveEvent}
}

// New is a hike of the person's to put on a day.
type New struct {
	Hike   domain.Hike `json:"hike"`
	Day    int         `json:"day"`
	Starts string      `json:"starts"`
	Ends   string      `json:"ends"`
}

// Add puts it in the plan, for everyone in the trip to see. It returns its event's id.
func (s *Service) Add(ctx context.Context, me, trip string, in New) (string, error) {
	h, err := copied(in.Hike, me)
	if err != nil {
		return "", err
	}
	title := []rune(h.Name)
	return s.save(ctx, me, trip, "", plan.EventEdit{Day: in.Day, Title: string(title[:min(len(title), plan.MaxTitle)]),
		Starts: in.Starts, Ends: in.Ends, Hike: &h})
}

// copied is h as the copy of me's.
func copied(h domain.Hike, me string) (domain.Hike, error) {
	if !named(h.ID, h.Name) || !onEarth(h.Near[:]) || h.DistanceM < 0 || h.WalkS < 0 {
		return h, ErrHike
	}
	for _, seg := range h.Track {
		for _, p := range seg {
			if len(p) < 2 || len(p) > 3 || !onEarth(p) {
				return h, ErrHike
			}
		}
	}
	h.Owner = me
	return h, nil
}

func named(id, name string) bool {
	return id != "" && len(id) <= maxID && name != "" && utf8.RuneCountInString(name) <= maxName
}

// onEarth is whether p starts with a longitude and a latitude.
func onEarth(p []float64) bool { return math.Abs(p[0]) <= 180 && math.Abs(p[1]) <= 90 }

// Get is an event's hike with its track.
func (s *Service) Get(ctx context.Context, me, trip, event string) (domain.Hike, error) {
	if err := s.may(ctx, me, trip, spaces.Viewer); err != nil {
		return domain.Hike{}, err
	}
	return s.repo.EventHike(ctx, trip, event)
}

// Update has a hike's owner bring the copy up to date.
func (s *Service) Update(ctx context.Context, me, trip, event string, h domain.Hike) error {
	was, err := s.Get(ctx, me, trip, event)
	if err != nil {
		return err
	}
	if was.Owner != me || was.ID != h.ID {
		return domain.ErrForbidden
	}
	if h, err = copied(h, me); err != nil {
		return err
	}
	return s.repo.SetEventHike(ctx, trip, event, h)
}

// GPX is an event's hike as a file for a watch or a phone, and what to call it.
func (s *Service) GPX(ctx context.Context, me, trip, event string) (name string, file []byte, err error) {
	h, err := s.Get(ctx, me, trip, event)
	if err != nil {
		return "", nil, err
	}
	file, err = gpx(h)
	return h.Name, file, err
}

func (s *Service) may(ctx context.Context, me, trip string, least spaces.Role) error {
	t, err := s.trips.GetTrip(ctx, me, trip)
	if err != nil {
		return err
	}
	return t.Can(least)
}
