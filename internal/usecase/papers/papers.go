// Package papers reads what a ticket, a booking or a receipt says, from its text: kipitdocs's, which holds the papers.
package papers

import (
	"context"

	"github.com/kipit-labs/kipitrip/internal/domain"
)

type Service struct {
	trips domain.TripRepository
	clock domain.Clock
}

func NewService(trips domain.TripRepository, clock domain.Clock) *Service {
	return &Service{trips: trips, clock: clock}
}

// Read is what text seems to be and to say: the trip's days tell which dates it means.
func (s *Service) Read(ctx context.Context, me, trip, text string) (domain.Reading, error) {
	t, err := s.trips.GetTrip(ctx, me, trip)
	if err != nil {
		return domain.Reading{}, err
	}
	kind, ticket, receipt := Read(text, t.Starts, t.Ends, s.clock.Now())
	return domain.Reading{Kind: kind, Ticket: ticket, Receipt: receipt}, nil
}
