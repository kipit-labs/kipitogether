// Package papers shows a trip's papers, which are kipitdocs's, adds to them, and reads what a ticket says.
package papers

import (
	"context"
	"io"

	"github.com/kipit-labs/kipitid/social/spaces"

	"github.com/kipit-labs/kipitogether/internal/domain"
)

type Service struct {
	trips domain.TripRepository
	app   domain.PapersApp // nil: not connected to kipitid
	clock domain.Clock
}

func NewService(trips domain.TripRepository, app domain.PapersApp, clock domain.Clock) *Service {
	return &Service{trips: trips, app: app, clock: clock}
}

// Of are the trip's papers, nil when there are none to show: a trip of this app's own has none.
func (s *Service) Of(ctx context.Context, as domain.Asker, trip string) (*domain.Papers, error) {
	t, err := s.trips.GetTrip(ctx, as.User, trip)
	if err != nil || t.Space == "" || s.app == nil {
		return nil, err
	}
	return s.app.Papers(ctx, as, t.Space)
}

// Add puts a file in the trip's papers. What it says comes with Get, once it is read.
func (s *Service) Add(ctx context.Context, as domain.Asker, trip, name string, file io.Reader) (domain.Paper, error) {
	t, err := s.trip(ctx, as, trip, spaces.Editor)
	if err != nil {
		return domain.Paper{}, err
	}
	return s.app.AddPaper(ctx, as, t.Space, name, file)
}

// Get is a paper of the trip's, with what it seems to be and to say once it is read.
func (s *Service) Get(ctx context.Context, as domain.Asker, trip, id string) (domain.Paper, error) {
	t, err := s.trip(ctx, as, trip, spaces.Viewer)
	if err != nil {
		return domain.Paper{}, err
	}
	p, err := s.app.Paper(ctx, as, t.Space, id)
	if err == nil && p.Status == "read" {
		kind, ticket, receipt := Read(p.Text, t.Starts, t.Ends, s.clock.Now())
		p.Kind, p.Ticket, p.Receipt = kind, &ticket, &receipt
	}
	return p, err
}

func (s *Service) trip(ctx context.Context, as domain.Asker, id string, least spaces.Role) (domain.Trip, error) {
	t, err := s.trips.GetTrip(ctx, as.User, id)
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
