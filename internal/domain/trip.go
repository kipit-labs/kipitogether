package domain

import (
	"context"
	"time"

	"github.com/kipit-labs/kipitid/social/spaces"
)

// Person is someone at kipitid, by their id there.
type Person struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// Trip is a group of kind trip, as one of its members sees it: kipitid's, by its id there, but for the time zone. Its days
// are numbered from 1: the first is Starts, once there are dates.
type Trip struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	// Starts and Ends are its first and last day, YYYY-MM-DD, both "" without dates.
	Starts string `json:"starts"`
	Ends   string `json:"ends"`
	// TimeZone is the IANA name its times are in, "" until someone says.
	TimeZone   string     `json:"timeZone"`
	ArchivedAt *time.Time `json:"archivedAt,omitempty"`
	// Role is the reader's.
	Role spaces.Role `json:"role"`
}

// Can is spaces.ErrRole unless the reader may do what needs at least least.
func (t Trip) Can(least spaces.Role) error {
	rank := map[spaces.Role]int{spaces.Viewer: 1, spaces.Editor: 2, spaces.Owner: 3}
	if rank[t.Role] < rank[least] {
		return spaces.ErrRole
	}
	return nil
}

// Location is the trip's time zone, UTC when it has none.
func (t Trip) Location() *time.Location {
	if l, err := time.LoadLocation(t.TimeZone); err == nil {
		return l
	}
	return time.UTC
}

// Date is the calendar date of its day n, "" without dates.
func (t Trip) Date(n int) string {
	first, err := time.Parse(time.DateOnly, t.Starts)
	if err != nil {
		return ""
	}
	return first.AddDate(0, 0, n-1).Format(time.DateOnly)
}

// Member is someone in a trip.
type Member struct {
	Person Person      `json:"person"`
	Role   spaces.Role `json:"role"`
}

// Plan is a trip whole: what the screens show of it.
type Plan struct {
	Trip
	Members []Member `json:"members"`
	Guests  []Guest  `json:"guests"`
	Events  []Event  `json:"events"`
	Todos   []Todo   `json:"todos"`
	Packing []Thing  `json:"packing"`
	Polls   []Poll   `json:"polls"`
}

// TripRepository reads the trips someone is in: any other is ErrNotFound. kipitid's sync writes them.
type TripRepository interface {
	// ListTrips are user's, the first to start first.
	ListTrips(ctx context.Context, user string) ([]Trip, error)
	GetTrip(ctx context.Context, user, id string) (Trip, error)
	GetPlan(ctx context.Context, user, id string) (Plan, error)
	SetTimeZone(ctx context.Context, id, zone string) error
}
