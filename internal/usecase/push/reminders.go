package push

import (
	"context"
	"log/slog"
	"time"

	"github.com/kipit-labs/kipitogether/internal/domain"
)

const (
	remindEvery = 10 * time.Minute
	// remindFrom is the hour of the day before, in the trip's time zone, reminders go from.
	remindFrom = 9
)

// Reminders tells people of what is tomorrow, once.
type Reminders struct {
	repo  domain.ReminderRepository
	push  *Service
	clock domain.Clock
}

func NewReminders(repo domain.ReminderRepository, ps *Service, clock domain.Clock) *Reminders {
	return &Reminders{repo: repo, push: ps, clock: clock}
}

// Run sends them as they come due, until ctx ends.
func (r *Reminders) Run(ctx context.Context, log *slog.Logger) {
	tick := time.NewTicker(remindEvery)
	defer tick.Stop()
	for {
		if err := r.Send(ctx); err != nil && ctx.Err() == nil {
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
func (r *Reminders) Send(ctx context.Context) error {
	now := r.clock.Now().UTC()
	// Tomorrow somewhere in the world is today, tomorrow or the day after in UTC.
	due, err := r.repo.DueReminders(ctx, now.Format(time.DateOnly), now.AddDate(0, 0, 2).Format(time.DateOnly))
	if err != nil {
		return err
	}
	for _, d := range due {
		there := now.In(d.Trip.Location())
		on := d.Trip.Starts
		if d.Todo != nil {
			on = d.Todo.Due
		}
		if on != there.AddDate(0, 0, 1).Format(time.DateOnly) || there.Hour() < remindFrom {
			continue
		}
		// Marked first: a reminder lost to a crash is better than one sent every ten minutes.
		if err := r.repo.MarkReminded(ctx, d); err != nil {
			return err
		}
		r.push.Tomorrow(ctx, d)
	}
	return nil
}
