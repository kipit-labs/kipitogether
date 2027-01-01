package http

import (
	"encoding/json"
	"fmt"
	"mime"
	"net/http"
	"strings"

	"github.com/kipit-labs/kipitid/social/spaces"

	"github.com/kipit-labs/kipitrip/internal/domain"
	"github.com/kipit-labs/kipitrip/internal/usecase/calendar"
	"github.com/kipit-labs/kipitrip/internal/usecase/hikes"
	"github.com/kipit-labs/kipitrip/internal/usecase/money"
	"github.com/kipit-labs/kipitrip/internal/usecase/papers"
	"github.com/kipit-labs/kipitrip/internal/usecase/plan"
	"github.com/kipit-labs/kipitrip/internal/usecase/push"
	"github.com/kipit-labs/kipitrip/internal/usecase/trips"
)

// body is r's, of at most 64 KiB.
func body[T any](w http.ResponseWriter, r *http.Request) (T, error) {
	var in T
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 64<<10)).Decode(&in); err != nil {
		return in, fmt.Errorf("%w: %w", domain.ErrInvalid, err)
	}
	return in, nil
}

// reply answers v with status, or err.
func (a *API) reply(w http.ResponseWriter, status int, v any, err error) {
	switch {
	case err != nil:
		a.fail(w, err)
	case v == nil:
		w.WriteHeader(status)
	default:
		writeJSON(w, status, v)
	}
}

// with serves a route reading a T and answering nothing.
func with[T any](a *API, do func(r *http.Request, in T) error) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		in, err := body[T](w, r)
		if err == nil {
			err = do(r, in)
		}
		a.reply(w, http.StatusNoContent, nil, err)
	}
}

// without is with for a route reading nothing.
func without(a *API, do func(r *http.Request) error) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) { a.reply(w, http.StatusNoContent, nil, do(r)) }
}

// making serves a route reading a T and making something, answering its id.
func making[T any](a *API, do func(r *http.Request, in T) (string, error)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		in, err := body[T](w, r)
		var id string
		if err == nil {
			id, err = do(r, in)
		}
		a.reply(w, http.StatusCreated, map[string]string{"id": id}, err)
	}
}

// mountTrips serves the trips the person is in: any other is a 404.
func (a *API) mountTrips(mux *http.ServeMux, ts *trips.Service) {
	trip := func(r *http.Request) string { return r.PathValue("trip") }
	mux.HandleFunc("GET /api/trips", func(w http.ResponseWriter, r *http.Request) {
		list, err := ts.List(r.Context(), a.me(r).ID)
		a.reply(w, http.StatusOK, list, err)
	})
	mux.HandleFunc("POST /api/trips", making(a, func(r *http.Request, in trips.New) (string, error) {
		t, err := ts.Create(r.Context(), a.me(r).ID, in)
		return t.ID, err
	}))
	mux.HandleFunc("GET /api/trips/{trip}", func(w http.ResponseWriter, r *http.Request) {
		p, err := ts.Plan(r.Context(), a.me(r).ID, trip(r))
		a.reply(w, http.StatusOK, p, err)
	})
	mux.HandleFunc("PATCH /api/trips/{trip}", with(a, func(r *http.Request, in trips.Change) error {
		return ts.Edit(r.Context(), a.me(r).ID, trip(r), in)
	}))
	mux.HandleFunc("DELETE /api/trips/{trip}", without(a, func(r *http.Request) error {
		return ts.Delete(r.Context(), a.me(r).ID, trip(r))
	}))
	mux.HandleFunc("PUT /api/trips/{trip}/members/{user}", with(a, func(r *http.Request, in struct{ Role spaces.Role }) error {
		return ts.SetMember(r.Context(), a.me(r).ID, trip(r), r.PathValue("user"), in.Role)
	}))
	mux.HandleFunc("DELETE /api/trips/{trip}/members/{user}", without(a, func(r *http.Request) error {
		return ts.RemoveMember(r.Context(), a.me(r).ID, trip(r), r.PathValue("user"))
	}))
}

// mountPlan serves what is in a trip.
func (a *API) mountPlan(mux *http.ServeMux, ps *plan.Service) {
	const trip = "/api/trips/{trip}"
	at := func(r *http.Request) (me, trip, id string) { return a.me(r).ID, r.PathValue("trip"), r.PathValue("id") }

	mux.HandleFunc("POST "+trip+"/events", making(a, func(r *http.Request, in plan.EventEdit) (string, error) {
		me, trip, _ := at(r)
		return ps.SaveEvent(r.Context(), me, trip, "", in)
	}))
	mux.HandleFunc("PUT "+trip+"/events/{id}", with(a, func(r *http.Request, in plan.EventEdit) error {
		me, trip, id := at(r)
		_, err := ps.SaveEvent(r.Context(), me, trip, id, in)
		return err
	}))
	mux.HandleFunc("DELETE "+trip+"/events/{id}", without(a, func(r *http.Request) error {
		me, trip, id := at(r)
		return ps.DeleteEvent(r.Context(), me, trip, id)
	}))
	for method, want := range map[string]bool{"PUT ": true, "DELETE ": false} {
		mux.HandleFunc(method+trip+"/events/{id}/vote", without(a, func(r *http.Request) error {
			me, trip, id := at(r)
			return ps.VoteEvent(r.Context(), me, trip, id, want)
		}))
	}

	mux.HandleFunc("POST "+trip+"/todos", making(a, func(r *http.Request, in domain.Todo) (string, error) {
		me, trip, _ := at(r)
		in.ID = ""
		return ps.SaveTodo(r.Context(), me, trip, in)
	}))
	mux.HandleFunc("PUT "+trip+"/todos/{id}", with(a, func(r *http.Request, in domain.Todo) error {
		me, trip, id := at(r)
		in.ID = id
		_, err := ps.SaveTodo(r.Context(), me, trip, in)
		return err
	}))
	mux.HandleFunc("PUT "+trip+"/todos/{id}/done", with(a, func(r *http.Request, in struct{ Done bool }) error {
		me, trip, id := at(r)
		return ps.SetTodoDone(r.Context(), me, trip, id, in.Done)
	}))
	mux.HandleFunc("DELETE "+trip+"/todos/{id}", without(a, func(r *http.Request) error {
		me, trip, id := at(r)
		return ps.DeleteTodo(r.Context(), me, trip, id)
	}))

	type newThing struct {
		Text   string `json:"text"`
		Shared bool   `json:"shared"`
	}
	mux.HandleFunc("POST "+trip+"/packing", making(a, func(r *http.Request, in newThing) (string, error) {
		me, trip, _ := at(r)
		return ps.AddThing(r.Context(), me, trip, in.Text, in.Shared)
	}))
	mux.HandleFunc("DELETE "+trip+"/packing/{id}", without(a, func(r *http.Request) error {
		me, trip, id := at(r)
		return ps.DeleteThing(r.Context(), me, trip, id)
	}))
	mux.HandleFunc("PUT "+trip+"/packing/{id}/person", with(a, func(r *http.Request, in struct{ Person string }) error {
		me, trip, id := at(r)
		return ps.GiveThing(r.Context(), me, trip, id, in.Person)
	}))
	mux.HandleFunc("PUT "+trip+"/packing/{id}/mine", with(a, func(r *http.Request, in struct{ Mine bool }) error {
		me, trip, id := at(r)
		return ps.BringThing(r.Context(), me, trip, id, in.Mine)
	}))
	mux.HandleFunc("PUT "+trip+"/packing/{id}/packed", with(a, func(r *http.Request, in struct{ Packed bool }) error {
		me, trip, id := at(r)
		return ps.PackThing(r.Context(), me, trip, id, in.Packed)
	}))

	mux.HandleFunc("POST "+trip+"/again", func(w http.ResponseWriter, r *http.Request) {
		in, err := body[plan.Again](w, r)
		var made plan.Made
		if err == nil {
			made, err = ps.Again(r.Context(), a.me(r).ID, r.PathValue("trip"), in)
		}
		a.reply(w, http.StatusCreated, made, err)
	})

	type ask struct {
		Question string       `json:"question"`
		Dates    []plan.Range `json:"dates"`
		Choices  []string     `json:"choices"`
	}
	mux.HandleFunc("POST "+trip+"/polls", making(a, func(r *http.Request, in ask) (string, error) {
		return ps.Ask(r.Context(), a.me(r), r.PathValue("trip"), in.Question, in.Dates, in.Choices)
	}))
	mux.HandleFunc("PUT "+trip+"/polls/{id}/answers", with(a, func(r *http.Request, in map[string]domain.Answer) error {
		me, trip, id := at(r)
		return ps.Answer(r.Context(), me, trip, id, in)
	}))
	mux.HandleFunc("POST "+trip+"/polls/{id}/close", with(a, func(r *http.Request, in struct{ Choice string }) error {
		me, trip, id := at(r)
		return ps.Close(r.Context(), me, trip, id, in.Choice)
	}))
	mux.HandleFunc("POST "+trip+"/polls/{id}/nudge", without(a, func(r *http.Request) error {
		return ps.Nudge(r.Context(), a.me(r), r.PathValue("trip"), r.PathValue("id"))
	}))
	mux.HandleFunc("DELETE "+trip+"/polls/{id}", without(a, func(r *http.Request) error {
		me, trip, id := at(r)
		return ps.DeletePoll(r.Context(), me, trip, id)
	}))
}

// asker is who the other apps are asked as.
func (a *API) asker(r *http.Request) domain.Asker {
	u, sess, _ := a.acc.User(r)
	return domain.Asker{User: u.ID, SID: sess.SID}
}

// mountMoney serves a trip's money, kipitspend's: null when there is none to show.
func (a *API) mountMoney(mux *http.ServeMux, ms *money.Service) {
	mux.HandleFunc("GET /api/trips/{trip}/money", func(w http.ResponseWriter, r *http.Request) {
		m, err := ms.Of(r.Context(), a.asker(r), r.PathValue("trip"))
		a.reply(w, http.StatusOK, m, err)
	})
	mux.HandleFunc("POST /api/trips/{trip}/expenses", with(a, func(r *http.Request, in domain.Expense) error {
		return ms.Add(r.Context(), a.asker(r), r.PathValue("trip"), in)
	}))
}

// mountHikes serves the hikes of a trip's plan, copies of kipitrek's, and the person's own there to add one.
func (a *API) mountHikes(mux *http.ServeMux, hs *hikes.Service) {
	// null when there is no kipitrek for them
	mux.HandleFunc("GET /api/trips/{trip}/hikes", func(w http.ResponseWriter, r *http.Request) {
		p, err := hs.Planned(r.Context(), a.asker(r), r.PathValue("trip"))
		a.reply(w, http.StatusOK, p, err)
	})
	mux.HandleFunc("POST /api/trips/{trip}/hikes", making(a, func(r *http.Request, in hikes.New) (string, error) {
		return hs.Add(r.Context(), a.asker(r), r.PathValue("trip"), in)
	}))
	mux.HandleFunc("GET /api/trips/{trip}/events/{id}/hike", func(w http.ResponseWriter, r *http.Request) {
		h, err := hs.Get(r.Context(), a.asker(r), r.PathValue("trip"), r.PathValue("id"))
		a.reply(w, http.StatusOK, h, err)
	})
	mux.HandleFunc("GET /api/trips/{trip}/events/{id}/hike.gpx", func(w http.ResponseWriter, r *http.Request) {
		name, file, err := hs.GPX(r.Context(), a.me(r).ID, r.PathValue("trip"), r.PathValue("id"))
		if err != nil {
			a.fail(w, err)
			return
		}
		w.Header().Set("Content-Type", "application/gpx+xml")
		w.Header().Set("Content-Disposition", mime.FormatMediaType("attachment", map[string]string{"filename": fileName(name) + ".gpx"}))
		_, _ = w.Write(file)
	})
}

// mountWalks serves the hikes a trip's members recorded and show it, and the person's own there to show.
func (a *API) mountWalks(mux *http.ServeMux, hs *hikes.Service) {
	const all, one = "/api/trips/{trip}/walks", "/api/trips/{trip}/walks/{id}"
	mux.HandleFunc("GET "+all, func(w http.ResponseWriter, r *http.Request) {
		ws, err := hs.Walks(r.Context(), a.me(r).ID, r.PathValue("trip"))
		a.reply(w, http.StatusOK, ws, err)
	})
	// null when there is no kipitrek for them
	mux.HandleFunc("GET /api/trips/{trip}/my-walks", func(w http.ResponseWriter, r *http.Request) {
		ws, err := hs.Mine(r.Context(), a.asker(r), r.PathValue("trip"))
		a.reply(w, http.StatusOK, ws, err)
	})
	mux.HandleFunc("GET "+one, func(w http.ResponseWriter, r *http.Request) {
		h, err := hs.Walk(r.Context(), a.me(r).ID, r.PathValue("trip"), r.PathValue("id"))
		a.reply(w, http.StatusOK, h, err)
	})
	mux.HandleFunc("PUT "+one, without(a, func(r *http.Request) error {
		return hs.Show(r.Context(), a.asker(r), r.PathValue("trip"), r.PathValue("id"))
	}))
	mux.HandleFunc("DELETE "+one, without(a, func(r *http.Request) error {
		return hs.Hide(r.Context(), a.me(r).ID, r.PathValue("trip"), r.PathValue("id"))
	}))
}

// fileName is name without what a file's can't have.
func fileName(name string) string {
	return strings.Map(func(r rune) rune {
		if r < ' ' || strings.ContainsRune(`/\:*?"<>|`, r) {
			return '-'
		}
		return r
	}, name)
}

// mountPapers serves a trip's papers, kipitdocs's: null when there are none to show.
func (a *API) mountPapers(mux *http.ServeMux, ps *papers.Service) {
	mux.HandleFunc("GET /api/trips/{trip}/papers", func(w http.ResponseWriter, r *http.Request) {
		p, err := ps.Of(r.Context(), a.asker(r), r.PathValue("trip"))
		a.reply(w, http.StatusOK, p, err)
	})
	// The body is the file itself, ?name= what it is called: it goes through to kipitdocs, never kept here.
	mux.HandleFunc("POST /api/trips/{trip}/papers", func(w http.ResponseWriter, r *http.Request) {
		file, done := fileOf(w, r)
		defer done()
		p, err := ps.Add(r.Context(), a.asker(r), r.PathValue("trip"), r.URL.Query().Get("name"), file)
		a.reply(w, http.StatusCreated, p, err)
	})
	mux.HandleFunc("GET /api/trips/{trip}/papers/{id}", func(w http.ResponseWriter, r *http.Request) {
		p, err := ps.Get(r.Context(), a.asker(r), r.PathValue("trip"), r.PathValue("id"))
		a.reply(w, http.StatusOK, p, err)
	})
}

// mountPush serves the person's browsers that get notifications.
func (a *API) mountPush(mux *http.ServeMux, ps *push.Service) {
	mux.HandleFunc("GET /api/push", func(w http.ResponseWriter, r *http.Request) {
		d, err := ps.Devices(r.Context(), a.me(r))
		a.reply(w, http.StatusOK, d, err)
	})
	mux.HandleFunc("PUT /api/push/subscription", with(a, func(r *http.Request, in push.Subscription) error {
		return ps.Subscribe(r.Context(), a.me(r), in)
	}))
	mux.HandleFunc("DELETE /api/push/subscription", with(a, func(r *http.Request, in struct{ Endpoint string }) error {
		return ps.Unsubscribe(r.Context(), a.me(r), in.Endpoint)
	}))
}

// calendarPath is where a calendar app reads a person's trips; the token in it is the only key.
const calendarPath = "GET /api/calendar/{token}"

// mountCalendar serves the person's calendar link, "" while they have none, and what is behind it.
func (a *API) mountCalendar(mux *http.ServeMux, cs *calendar.Service) {
	answer := func(w http.ResponseWriter, token string, err error) {
		link := ""
		if token != "" {
			link = a.cfg.AppURL + "/api/calendar/" + token + ".ics"
		}
		a.reply(w, http.StatusOK, map[string]string{"link": link}, err)
	}
	mux.HandleFunc("GET /api/me/calendar", func(w http.ResponseWriter, r *http.Request) {
		token, err := cs.Token(r.Context(), a.me(r).ID)
		answer(w, token, err)
	})
	mux.HandleFunc("POST /api/me/calendar", func(w http.ResponseWriter, r *http.Request) {
		token, err := cs.Make(r.Context(), a.me(r).ID)
		answer(w, token, err)
	})
	mux.HandleFunc("DELETE /api/me/calendar", without(a, func(r *http.Request) error { return cs.Remove(r.Context(), a.me(r).ID) }))
	mux.HandleFunc(calendarPath, func(w http.ResponseWriter, r *http.Request) {
		feed, err := cs.Feed(r.Context(), strings.TrimSuffix(r.PathValue("token"), ".ics"))
		if err != nil {
			a.fail(w, err)
			return
		}
		w.Header().Set("Content-Type", "text/calendar; charset=utf-8")
		_, _ = w.Write([]byte(feed))
	})
}
