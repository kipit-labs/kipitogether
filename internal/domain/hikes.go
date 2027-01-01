package domain

import "context"

// Hike is a route someone planned in kipitrek. Put in a trip's plan it is a copy, for everyone in the trip, whoever may
// use kipitrek: its owner chose to, and it is gone with its event.
type Hike struct {
	// ID is the hike's in kipitrek, and URL its page there, for its owner.
	ID  string `json:"id"`
	URL string `json:"url"`
	// Owner is the person here whose it is, "" for one not in a plan.
	Owner          string   `json:"owner,omitempty"`
	Name           string   `json:"name"`
	DistanceM      float64  `json:"distanceM"`
	ElevationGainM float64  `json:"elevationGainM"`
	ElevationLossM float64  `json:"elevationLossM"`
	MaxEleM        *float64 `json:"maxEleM,omitempty"`
	// WalkS is the time to walk it at its owner's pace, without breaks.
	WalkS float64 `json:"walkS"`
	// Profile is its heights, as [distance, height] in meters, nil when they aren't known.
	Profile [][2]float64 `json:"profile,omitempty"`
	// Near is the middle of where it goes, [lon, lat], for the sun there.
	Near [2]float64 `json:"near"`
	// Track is its segments, as [lon, lat] or [lon, lat, height], only in one asked for by itself.
	Track [][][]float64 `json:"track,omitempty"`
}

// PlannedHikes are someone's, to pick one from. URL is where they plan another.
type PlannedHikes struct {
	URL   string `json:"url"`
	Hikes []Hike `json:"hikes"`
}

// HikesApp is kipitrek, asked as a person about the hikes they plan, and no others.
type HikesApp interface {
	// Planned is nil when there is no kipitrek here, or none they may use.
	Planned(ctx context.Context, as Asker) (*PlannedHikes, error)
	// Hike is one of them with its track; ErrNotFound when it isn't one.
	Hike(ctx context.Context, as Asker, id string) (Hike, error)
}

// HikeRepository holds the hikes in the plans, by their event. A trip's events come with theirs, without the track;
// PlanRepository.SaveEvent adds one with its event.
type HikeRepository interface {
	// EventHike is the event's hike with its track; ErrNotFound without one.
	EventHike(ctx context.Context, trip, event string) (Hike, error)
	// SetEventHike changes the one an event has.
	SetEventHike(ctx context.Context, trip, event string, h Hike) error
}
