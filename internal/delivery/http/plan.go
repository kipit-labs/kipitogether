package http

import (
	"net/http"

	"github.com/kipit-labs/kipitrip/internal/domain"
	"github.com/kipit-labs/kipitrip/internal/usecase/plan"
)

// mountPlan serves what is in a trip.
func (a *api) mountPlan(mux *http.ServeMux) {
	ps := a.Plan

	mux.HandleFunc("POST "+group+"/events", making(a, func(r *http.Request, in plan.EventEdit) (string, error) {
		me, trip, _ := at(r)
		return ps.SaveEvent(r.Context(), me, trip, "", in)
	}))
	mux.HandleFunc("PUT "+group+"/events/{id}", with(a, func(r *http.Request, in plan.EventEdit) error {
		me, trip, id := at(r)
		_, err := ps.SaveEvent(r.Context(), me, trip, id, in)
		return err
	}))
	mux.HandleFunc("DELETE "+group+"/events/{id}", without(a, func(r *http.Request) error {
		me, trip, id := at(r)
		return ps.DeleteEvent(r.Context(), me, trip, id)
	}))
	for method, want := range map[string]bool{"PUT ": true, "DELETE ": false} {
		mux.HandleFunc(method+group+"/events/{id}/vote", without(a, func(r *http.Request) error {
			me, trip, id := at(r)
			return ps.VoteEvent(r.Context(), me, trip, id, want)
		}))
	}

	mux.HandleFunc("POST "+group+"/todos", making(a, func(r *http.Request, in domain.Todo) (string, error) {
		me, trip, _ := at(r)
		in.ID = ""
		return ps.SaveTodo(r.Context(), me, trip, in)
	}))
	mux.HandleFunc("PUT "+group+"/todos/{id}", with(a, func(r *http.Request, in domain.Todo) error {
		me, trip, id := at(r)
		in.ID = id
		_, err := ps.SaveTodo(r.Context(), me, trip, in)
		return err
	}))
	mux.HandleFunc("PUT "+group+"/todos/{id}/done", with(a, func(r *http.Request, in struct{ Done bool }) error {
		me, trip, id := at(r)
		return ps.SetTodoDone(r.Context(), me, trip, id, in.Done)
	}))
	mux.HandleFunc("DELETE "+group+"/todos/{id}", without(a, func(r *http.Request) error {
		me, trip, id := at(r)
		return ps.DeleteTodo(r.Context(), me, trip, id)
	}))

	type newThing struct {
		Text   string `json:"text"`
		Shared bool   `json:"shared"`
	}
	mux.HandleFunc("POST "+group+"/packing", making(a, func(r *http.Request, in newThing) (string, error) {
		me, trip, _ := at(r)
		return ps.AddThing(r.Context(), me, trip, in.Text, in.Shared)
	}))
	mux.HandleFunc("DELETE "+group+"/packing/{id}", without(a, func(r *http.Request) error {
		me, trip, id := at(r)
		return ps.DeleteThing(r.Context(), me, trip, id)
	}))
	mux.HandleFunc("PUT "+group+"/packing/{id}/person", with(a, func(r *http.Request, in struct{ Person string }) error {
		me, trip, id := at(r)
		return ps.GiveThing(r.Context(), me, trip, id, in.Person)
	}))
	mux.HandleFunc("PUT "+group+"/packing/{id}/mine", with(a, func(r *http.Request, in struct{ Mine bool }) error {
		me, trip, id := at(r)
		return ps.BringThing(r.Context(), me, trip, id, in.Mine)
	}))
	mux.HandleFunc("PUT "+group+"/packing/{id}/packed", with(a, func(r *http.Request, in struct{ Packed bool }) error {
		me, trip, id := at(r)
		return ps.PackThing(r.Context(), me, trip, id, in.Packed)
	}))
}

func (a *api) mountPolls(mux *http.ServeMux) {
	ps := a.Plan
	type ask struct {
		Question string       `json:"question"`
		Dates    []plan.Range `json:"dates"`
		Choices  []string     `json:"choices"`
	}
	mux.HandleFunc("POST "+group+"/polls", making(a, func(r *http.Request, in ask) (string, error) {
		me, trip, _ := at(r)
		return ps.Ask(r.Context(), me, trip, in.Question, in.Dates, in.Choices)
	}))
	mux.HandleFunc("PUT "+group+"/polls/{id}/answers", with(a, func(r *http.Request, in map[string]domain.Answer) error {
		me, trip, id := at(r)
		return ps.Answer(r.Context(), me, trip, id, in)
	}))
	mux.HandleFunc("POST "+group+"/polls/{id}/close", with(a, func(r *http.Request, in struct{ Choice string }) error {
		me, trip, id := at(r)
		return ps.Close(r.Context(), me, trip, id, in.Choice)
	}))
	mux.HandleFunc("POST "+group+"/polls/{id}/nudge", without(a, func(r *http.Request) error {
		me, trip, id := at(r)
		return ps.Nudge(r.Context(), me, trip, id)
	}))
	mux.HandleFunc("DELETE "+group+"/polls/{id}", without(a, func(r *http.Request) error {
		me, trip, id := at(r)
		return ps.DeletePoll(r.Context(), me, trip, id)
	}))
}
