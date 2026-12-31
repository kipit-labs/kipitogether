// Package money shows a trip's money, which is kipitspend's, and adds expenses to it.
package money

import (
	"context"

	"github.com/kipit-labs/kipitid/social/spaces"

	"github.com/kipit-labs/kipitogether/internal/domain"
)

type Service struct {
	trips domain.TripRepository
	app   domain.MoneyApp // nil: not connected to kipitid
}

func NewService(trips domain.TripRepository, app domain.MoneyApp) *Service {
	return &Service{trips: trips, app: app}
}

// Of is the trip's money, nil when there is none to show: a trip of this app's own has none.
func (s *Service) Of(ctx context.Context, as domain.Asker, trip string) (*domain.Money, error) {
	t, err := s.trips.GetTrip(ctx, as.User, trip)
	if err != nil || t.Space == "" || s.app == nil {
		return nil, err
	}
	return s.app.Money(ctx, as, t.Space)
}

func (s *Service) Add(ctx context.Context, as domain.Asker, trip string, e domain.Expense) error {
	t, err := s.trips.GetTrip(ctx, as.User, trip)
	if err != nil {
		return err
	}
	if err := t.Can(spaces.Editor); err != nil {
		return err
	}
	if t.Space == "" || s.app == nil {
		return domain.ErrNotFound
	}
	return s.app.AddExpense(ctx, as, t.Space, e)
}
