// Package http exposes the use cases over JSON/HTTP, to people in kipitworld: who asks is backend.Person. A trip is a group
// of kipitid's, by its id there; any the person isn't in is a 404.
package http

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"

	"github.com/kipit-labs/kipitid/client/backend"

	"github.com/kipit-labs/kipitrip/internal/domain"
	"github.com/kipit-labs/kipitrip/internal/usecase/calendar"
	"github.com/kipit-labs/kipitrip/internal/usecase/cards"
	"github.com/kipit-labs/kipitrip/internal/usecase/guests"
	"github.com/kipit-labs/kipitrip/internal/usecase/hikes"
	"github.com/kipit-labs/kipitrip/internal/usecase/papers"
	"github.com/kipit-labs/kipitrip/internal/usecase/plan"
	"github.com/kipit-labs/kipitrip/internal/usecase/trips"
)

// Services are the use cases the API serves.
type Services struct {
	Trips    *trips.Service
	Plan     *plan.Service
	Calendar *calendar.Service
	Papers   *papers.Service
	Hikes    *hikes.Service
	Guests   *guests.Service
	Cards    *cards.Service
}

type api struct {
	Services
	backend.Answers
	// again tries once more after kipitid's news, what needs a group just made there.
	again Again
}

// Again is backend.Backend's.
type Again func(ctx context.Context, do func() error) error

// New are the routes, for a handler that says who asks (backend.Handler).
func New(s Services, again Again, log *slog.Logger) *http.ServeMux {
	a := &api{s, backend.Answers{Log: log}, again}
	mux := http.NewServeMux()
	a.mountTrips(mux)
	a.mountPlan(mux)
	a.mountPolls(mux)
	a.mountHikes(mux)
	a.mountGuests(mux)
	a.mountCalendar(mux)
	mux.HandleFunc("/", func(w http.ResponseWriter, _ *http.Request) { a.Fail(w, domain.ErrNotFound) })
	return mux
}

// group is where a trip's routes start.
const group = "/api/groups/{group}"

// at is who asks, in which trip, of which thing in it.
func at(r *http.Request) (me, trip, id string) {
	return backend.Person(r.Context()), r.PathValue("group"), r.PathValue("id")
}

// maxCopy is what a hike's copy weighs at most: a long one, with a point every few meters.
const maxCopy = 8 << 20

// readCopy is Read for a hike.
func (a *api) readCopy(w http.ResponseWriter, r *http.Request, v any) bool {
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxCopy)).Decode(v); err != nil {
		a.Fail(w, fmt.Errorf("%w: %w", domain.ErrInvalid, err))
		return false
	}
	return true
}

// with serves a route reading a T and answering nothing.
func with[T any](a *api, do func(r *http.Request, in T) error) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var in T
		if a.Read(w, r, &in) {
			a.Reply(w, http.StatusNoContent, nil, do(r, in))
		}
	}
}

// without is with for a route reading nothing.
func without(a *api, do func(r *http.Request) error) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) { a.Reply(w, http.StatusNoContent, nil, do(r)) }
}

// making serves a route reading a T and making something, answering its id.
func making[T any](a *api, do func(r *http.Request, in T) (string, error)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var in T
		if a.Read(w, r, &in) {
			id, err := do(r, in)
			a.Reply(w, http.StatusCreated, map[string]string{"id": id}, err)
		}
	}
}

// getting serves a route reading nothing and answering a T.
func getting[T any](a *api, do func(r *http.Request) (T, error)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		v, err := do(r)
		a.Reply(w, http.StatusOK, v, err)
	}
}

func (a *api) mountTrips(mux *http.ServeMux) {
	mux.HandleFunc("GET "+group, getting(a, func(r *http.Request) (domain.Plan, error) {
		me, trip, _ := at(r)
		var p domain.Plan
		err := a.again(r.Context(), func() (err error) { // its page opens as soon as it is made
			p, err = a.Trips.Plan(r.Context(), me, trip)
			return err
		})
		return p, err
	}))
	mux.HandleFunc("PATCH "+group, with(a, func(r *http.Request, in struct{ TimeZone *string }) error {
		me, trip, _ := at(r)
		if in.TimeZone == nil {
			return domain.ErrInvalid
		}
		return a.again(r.Context(), func() error { return a.Trips.SetTimeZone(r.Context(), me, trip, *in.TimeZone) })
	}))
	mux.HandleFunc("POST "+group+"/again", with(a, func(r *http.Request, in plan.Again) error {
		me, trip, _ := at(r)
		return a.again(r.Context(), func() error { return a.Plan.Again(r.Context(), me, trip, in) })
	}))
	// What is shown of a trip where people talk about it.
	mux.HandleFunc("GET "+group+"/card", getting(a, func(r *http.Request) (cards.Trip, error) {
		me, trip, _ := at(r)
		var card cards.Trip
		err := a.again(r.Context(), func() (err error) { // shown in a chat as soon as it is made
			card, err = a.Cards.Trip(r.Context(), me, trip)
			return err
		})
		return card, err
	}))
	mux.HandleFunc("GET "+group+"/hikes/{id}/card", getting(a, func(r *http.Request) (cards.Hike, error) {
		me, trip, id := at(r)
		return a.Cards.Hike(r.Context(), me, trip, id)
	}))
	mux.HandleFunc("GET "+group+"/polls/{id}/card", getting(a, func(r *http.Request) (cards.Poll, error) {
		me, trip, id := at(r)
		return a.Cards.Poll(r.Context(), me, trip, id)
	}))
	// The text of a paper of kipitdocs's: it holds them, this only reads.
	mux.HandleFunc("POST "+group+"/papers/read", func(w http.ResponseWriter, r *http.Request) {
		var in struct{ Text string }
		if a.Read(w, r, &in) {
			me, trip, _ := at(r)
			said, err := a.Papers.Read(r.Context(), me, trip, in.Text)
			a.Reply(w, http.StatusOK, said, err)
		}
	})
	mux.HandleFunc("GET "+group+"/photo-clocks", getting(a, func(r *http.Request) (map[string]int, error) {
		me, trip, _ := at(r)
		return a.Trips.PhotoClocks(r.Context(), me, trip)
	}))
	mux.HandleFunc("PUT "+group+"/photo-clocks/{id}", with(a, func(r *http.Request, in struct{ Minutes int }) error {
		me, trip, id := at(r)
		return a.Trips.SetPhotoClock(r.Context(), me, trip, id, in.Minutes)
	}))
}
