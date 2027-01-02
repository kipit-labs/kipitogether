// Package reminders tells people of what is tomorrow: a trip that starts, or something they have to do.
package reminders

import (
	"context"
	"log/slog"
	"time"

	"github.com/kipit-labs/kipitrip/internal/domain"
)

const (
	remindEvery = 10 * time.Minute
	// remindFrom is the hour of the day before, in the trip's time zone, reminders go from.
	remindFrom = 9
)

// Service tells of each once.
type Service struct {
	repo    domain.ReminderRepository
	notices domain.Notices
	clock   domain.Clock
}

func NewService(repo domain.ReminderRepository, notices domain.Notices, clock domain.Clock) *Service {
	return &Service{repo: repo, notices: notices, clock: clock}
}

// Run sends them as they come due, until ctx ends.
func (s *Service) Run(ctx context.Context, log *slog.Logger) {
	tick := time.NewTicker(remindEvery)
	defer tick.Stop()
	for {
		if err := s.Send(ctx); err != nil && ctx.Err() == nil {
			log.Warn("reminders", "err", err)
		}
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
		}
	}
}

// Send sends those due now.
func (s *Service) Send(ctx context.Context) error {
	now := s.clock.Now().UTC()
	// Tomorrow somewhere in the world is today, tomorrow or the day after in UTC.
	due, err := s.repo.DueReminders(ctx, now.Format(time.DateOnly), now.AddDate(0, 0, 2).Format(time.DateOnly))
	if err != nil {
		return err
	}
	for _, d := range due {
		there := now.In(d.Trip.Location())
		on := d.Trip.Starts
		n := domain.Notice{Type: domain.NoticeStarts, Group: d.Trip.ID, Thing: d.Trip.ID, To: d.People, Name: d.Trip.Name}
		if d.Todo != nil {
			on = d.Todo.Due
			n.Type, n.Thing, n.Name = domain.NoticeDue, d.Todo.ID, d.Todo.Text
		}
		if on != there.AddDate(0, 0, 1).Format(time.DateOnly) || there.Hour() < remindFrom {
			continue
		}
		// Marked first: a reminder lost to a crash is better than one sent every ten minutes.
		if err := s.repo.MarkReminded(ctx, d); err != nil {
			return err
		}
		n.Item = n.Thing + " " + on
		s.notices.Tell(n)
	}
	return nil
}
