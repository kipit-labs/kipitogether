package domain

import (
	"context"
	"time"
)

// Walk is a hike someone recorded in kipitrek. Shown to a trip it is a copy, for everyone in it: its owner chose to.
type Walk struct {
	// ID is the hike's in kipitrek.
	ID string `json:"id"`
	// Owner is whose it is.
	Owner          string    `json:"owner,omitempty"`
	Name           string    `json:"name"`
	StartedAt      time.Time `json:"startedAt"`
	DurationS      float64   `json:"durationS"`
	DistanceM      float64   `json:"distanceM"`
	ElevationGainM float64   `json:"elevationGainM"`
	// Track is its segments, each point as [lon, lat, seconds since StartedAt, meters from the start], only in one asked
	// for by itself.
	Track [][][4]float64 `json:"track,omitempty"`
}

// WalkRepository holds the walks shown to trips.
type WalkRepository interface {
	// TripWalks come without their tracks, the first walked first.
	TripWalks(ctx context.Context, trip string) ([]Walk, error)
	TripWalk(ctx context.Context, trip, id string) (Walk, error)
	// SaveWalk shows one to the trip, in place of the same one shown before.
	SaveWalk(ctx context.Context, trip string, w Walk) error
	DeleteWalk(ctx context.Context, trip, id string) error
}

// ClockRepository holds how far off people's cameras were on a trip, in minutes to add to the times of their photos.
type ClockRepository interface {
	// PhotoClocks are by person, those at 0 left out.
	PhotoClocks(ctx context.Context, trip string) (map[string]int, error)
	SetPhotoClock(ctx context.Context, trip, user string, minutes int) error
}
