package http

import (
	"net/http"
	"strings"

	"github.com/kipit-labs/kipitrip/internal/domain"
	"github.com/kipit-labs/kipitrip/internal/usecase/guests"
)

// A guest's own routes: the secret of their link, as a bearer token, is the credential. A session is none.
const (
	guestTrip   = "GET /api/guest"
	guestWant   = "PUT /api/guest/events/{id}/vote"
	guestUnwant = "DELETE /api/guest/events/{id}/vote"
	guestDone   = "PUT /api/guest/todos/{id}/done"
	guestBring  = "PUT /api/guest/packing/{id}/mine"
	guestPack   = "PUT /api/guest/packing/{id}/packed"
	guestAnswer = "PUT /api/guest/polls/{id}/answers"
)

// mountGuests serves a trip's guests to its owners, and the trip to each guest.
func (a *API) mountGuests(mux *http.ServeMux, gs *guests.Service) {
	const all, one = "/api/trips/{trip}/guests", "/api/trips/{trip}/guests/{id}"
	// The link is answered this once. Its secret is after the #, which browsers send to no server: no log or proxy has it.
	made := func(w http.ResponseWriter, m guests.Made, err error) {
		a.reply(w, http.StatusCreated, map[string]string{"id": m.ID, "link": a.cfg.AppURL + "/g#" + m.Token}, err)
	}
	mux.HandleFunc("POST "+all, func(w http.ResponseWriter, r *http.Request) {
		in, err := body[struct{ Name string }](w, r)
		var m guests.Made
		if err == nil {
			m, err = gs.Invite(r.Context(), a.me(r).ID, r.PathValue("trip"), in.Name)
		}
		made(w, m, err)
	})
	mux.HandleFunc("POST "+one+"/link", func(w http.ResponseWriter, r *http.Request) {
		m, err := gs.Renew(r.Context(), a.me(r).ID, r.PathValue("trip"), r.PathValue("id"))
		made(w, m, err)
	})
	mux.HandleFunc("DELETE "+one, without(a, func(r *http.Request) error {
		return gs.Remove(r.Context(), a.me(r).ID, r.PathValue("trip"), r.PathValue("id"))
	}))

	token := func(r *http.Request) string { return strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ") }
	mux.HandleFunc(guestTrip, func(w http.ResponseWriter, r *http.Request) {
		v, err := gs.See(r.Context(), token(r))
		w.Header().Set("Cache-Control", "no-store")
		a.reply(w, http.StatusOK, v, err)
	})
	for route, want := range map[string]bool{guestWant: true, guestUnwant: false} {
		mux.HandleFunc(route, without(a, func(r *http.Request) error {
			return gs.Vote(r.Context(), token(r), r.PathValue("id"), want)
		}))
	}
	mux.HandleFunc(guestDone, with(a, func(r *http.Request, in struct{ Done bool }) error {
		return gs.SetTodoDone(r.Context(), token(r), r.PathValue("id"), in.Done)
	}))
	mux.HandleFunc(guestBring, with(a, func(r *http.Request, in struct{ Mine bool }) error {
		return gs.Bring(r.Context(), token(r), r.PathValue("id"), in.Mine)
	}))
	mux.HandleFunc(guestPack, with(a, func(r *http.Request, in struct{ Packed bool }) error {
		return gs.Pack(r.Context(), token(r), r.PathValue("id"), in.Packed)
	}))
	mux.HandleFunc(guestAnswer, with(a, func(r *http.Request, in map[string]domain.Answer) error {
		return gs.Answer(r.Context(), token(r), r.PathValue("id"), in)
	}))
}
