package plan

import (
	"context"

	"github.com/kipit-labs/kipitid/social/spaces"

	"github.com/kipit-labs/kipitrip/internal/domain"
	"github.com/kipit-labs/kipitrip/internal/ids"
)

// ErrNotNew is a trip with something in it already.
var ErrNotNew = domain.Coded(domain.ErrConflict, "trip_not_new", "this trip has something in it already")

// Again is what a new trip takes from another.
type Again struct {
	// From is the other trip.
	From  string `json:"from"`
	Todos bool   `json:"todos"`
	Ideas bool   `json:"ideas"`
	// Packing is what to bring, in no bag and brought by nobody yet.
	Packing bool `json:"packing"`
	// Plan is the days: their events without their tickets and routes, which are the other trip's.
	Plan bool `json:"plan"`
}

// Again fills a trip of me's with nothing in it from one they are in, with nothing done yet.
func (s *Service) Again(ctx context.Context, me, trip string, in Again) error {
	to, err := s.plan(ctx, me, trip, spaces.Editor)
	if err != nil {
		return err
	}
	if len(to.Events)+len(to.Todos)+len(to.Packing) > 0 {
		return ErrNotNew
	}
	p, err := s.plan(ctx, me, in.From, spaces.Viewer)
	if err != nil {
		return err
	}
	var es []domain.Event
	for _, e := range p.Events {
		if e.Day == 0 && in.Ideas || e.Day > 0 && in.Plan {
			es = append(es, domain.Event{ID: ids.New(), Day: e.Day, Title: e.Title, Note: e.Note, Place: e.Place, Starts: e.Starts, Ends: e.Ends})
		}
	}
	var ts []domain.Todo
	if in.Todos {
		for _, t := range p.Todos {
			if !isMember(to, t.Person) { // a guest too: their link is to the other trip
				t.Person = ""
			}
			ts = append(ts, domain.Todo{ID: ids.New(), Text: t.Text, Person: t.Person})
		}
	}
	var things []domain.Thing
	if in.Packing {
		for _, t := range p.Packing {
			things = append(things, domain.Thing{ID: ids.New(), Text: t.Text, Shared: t.Shared})
		}
	}
	return s.repo.AddPlan(ctx, trip, es, ts, things)
}
