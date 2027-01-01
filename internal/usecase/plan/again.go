package plan

import (
	"context"

	"github.com/kipit-labs/kipitid/social/spaces"

	"github.com/kipit-labs/kipitrip/internal/domain"
	"github.com/kipit-labs/kipitrip/internal/ids"
	"github.com/kipit-labs/kipitrip/internal/usecase/trips"
)

// Again is a new trip made from another: its name, and what comes along.
type Again struct {
	Name     string `json:"name"`
	TimeZone string `json:"timeZone"`
	People   bool   `json:"people"`
	Todos    bool   `json:"todos"`
	Ideas    bool   `json:"ideas"`
	// Packing is what to bring, in no bag and brought by nobody yet.
	Packing bool `json:"packing"`
	// Plan is the days: their events without their tickets and routes, which are the other trip's.
	Plan bool `json:"plan"`
}

// Made is the new trip, and the names of those who couldn't be added: an owner adds their own friends only.
type Made struct {
	ID      string   `json:"id"`
	Without []string `json:"without"`
}

// Again makes me a trip without dates from one they are in, with nothing done yet.
func (s *Service) Again(ctx context.Context, me, from string, in Again) (Made, error) {
	p, err := s.plan(ctx, me, from, spaces.Viewer)
	if err != nil {
		return Made{}, err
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
			// Guests stay with their trip: their link is to it.
			if !in.People && t.Person != me || isGuest(p, t.Person) {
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
	t, err := s.spaces.Create(ctx, me, trips.New{Name: in.Name, TimeZone: in.TimeZone})
	if err != nil {
		return Made{}, err
	}
	if err := s.repo.AddPlan(ctx, t.ID, es, ts, things); err != nil {
		_ = s.spaces.Delete(ctx, me, t.ID) // else trying again leaves an empty one each time
		return Made{}, err
	}
	out := Made{ID: t.ID, Without: []string{}}
	for _, m := range p.Members {
		if !in.People || m.Person.ID == me {
			continue
		}
		role := m.Role
		if role == spaces.Owner { // this one is me's
			role = spaces.Editor
		}
		if s.spaces.SetMember(ctx, me, t.ID, m.Person.ID, role) != nil {
			out.Without = append(out.Without, m.Person.Name)
		}
	}
	return out, nil
}
