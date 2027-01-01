package domain

import (
	"context"
	"time"
)

// Walk is a hike someone recorded in kipitrek. Shown to a trip it is a copy, for everyone in it: its owner chose to.
type Walk struct {
	// ID is the hike's in kipitrek.
	ID string `json:"id"`
	// Owner is the person here whose it is, "" for one not shown to a trip.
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

// WalksApp is kipitrek, asked as a person about the hikes they recorded, and no others.
type WalksApp interface {
	// Walks are those that started from from until to, nil when there is no kipitrek here, or none they may use.
	Walks(ctx context.Context, as Asker, from, to time.Time) ([]Walk, error)
	// Walk is one of them with its track; ErrNotFound when it isn't one.
	Walk(ctx context.Context, as Asker, id string) (Walk, error)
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
