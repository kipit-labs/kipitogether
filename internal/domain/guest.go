package domain

import (
	"context"
	"time"
)

const (
	// guestDaysAfter is how many days after the trip a guest's link still works, guestDays how many without dates.
	guestDaysAfter = 7
	guestDays      = 30
)

// Guest is someone on a trip without an account: whoever has their link is them.
type Guest struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	// Until is the last day their link works, YYYY-MM-DD where the trip is: it follows the trip's dates.
	Until string `json:"until"`
	// SeenAt is when they last opened it, to an hour or so, nil for never.
	SeenAt *time.Time `json:"seenAt,omitempty"`
	// MadeAt is when their link was, and By the name of who invited them, "" once that account is gone.
	MadeAt time.Time `json:"-"`
	By     string    `json:"-"`
}

// GuestUntil is the last day a guest's link made at made works on t.
func GuestUntil(t Trip, made time.Time) string {
	if end, err := time.Parse(time.DateOnly, t.Ends); err == nil {
		return end.AddDate(0, 0, guestDaysAfter).Format(time.DateOnly)
	}
	return made.In(t.Location()).AddDate(0, 0, guestDays).Format(time.DateOnly)
}

// GuestRepository keeps the guests of trips, whose id a use case got for an owner or a guest's link. Plans come with their
// guests, and what these want and answered.
type GuestRepository interface {
	// AddGuest adds g, invited by user, behind the link hash is of.
	AddGuest(ctx context.Context, trip, user string, g Guest, hash string) error
	// SetGuestLink replaces g's link by one made at made.
	SetGuestLink(ctx context.Context, trip, id, hash string, made time.Time) error
	// RemoveGuest takes them out, with their votes and answers; their to-dos are nobody's.
	RemoveGuest(ctx context.Context, trip, id string) error
	// GuestOf is whose link hash is of, and the trip whole; ErrNotFound for none, or a trip with no member left.
	GuestOf(ctx context.Context, hash string) (Guest, Plan, error)
	SetGuestSeen(ctx context.Context, id string, at time.Time) error
	// GuestVoteEvent and GuestAnswerPoll are as PlanRepository's, for a guest.
	GuestVoteEvent(ctx context.Context, trip, id, guest string, want bool) error
	GuestAnswerPoll(ctx context.Context, trip, id, guest string, answers map[string]Answer) error
}
