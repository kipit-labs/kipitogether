package http

import (
	"net/http"
	"strings"

	"github.com/kipit-labs/kipitrip/internal/domain"
)

// guest is where a guest's own routes start: the secret of their link, as a bearer token, is the credential.
const guest = "/api/public/guest"

// mountGuests serves a trip's guests to its owners, and the trip to each guest.
func (a *api) mountGuests(mux *http.ServeMux) {
	gs := a.Guests
	// The secret is answered this once. In the link it is after the #, which browsers send to no server: no log or proxy has it.
	mux.HandleFunc("POST "+group+"/guests", func(w http.ResponseWriter, r *http.Request) {
		var in struct{ Name string }
		if a.Read(w, r, &in) {
			me, trip, _ := at(r)
			m, err := gs.Invite(r.Context(), me, trip, in.Name)
			a.Reply(w, http.StatusCreated, m, err)
		}
	})
	mux.HandleFunc("POST "+group+"/guests/{id}/link", func(w http.ResponseWriter, r *http.Request) {
		me, trip, id := at(r)
		m, err := gs.Renew(r.Context(), me, trip, id)
		a.Reply(w, http.StatusCreated, m, err)
	})
	mux.HandleFunc("DELETE "+group+"/guests/{id}", without(a, func(r *http.Request) error {
		me, trip, id := at(r)
		return gs.Remove(r.Context(), me, trip, id)
	}))

	token := func(r *http.Request) string { return strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ") }
	mux.HandleFunc("GET "+guest, func(w http.ResponseWriter, r *http.Request) {
		v, err := gs.See(r.Context(), token(r))
		w.Header().Set("Cache-Control", "no-store")
		a.Reply(w, http.StatusOK, v, err)
	})
	for method, want := range map[string]bool{"PUT ": true, "DELETE ": false} {
		mux.HandleFunc(method+guest+"/events/{id}/vote", without(a, func(r *http.Request) error {
			return gs.Vote(r.Context(), token(r), r.PathValue("id"), want)
		}))
	}
	mux.HandleFunc("PUT "+guest+"/todos/{id}/done", with(a, func(r *http.Request, in struct{ Done bool }) error {
		return gs.SetTodoDone(r.Context(), token(r), r.PathValue("id"), in.Done)
	}))
	mux.HandleFunc("PUT "+guest+"/packing/{id}/mine", with(a, func(r *http.Request, in struct{ Mine bool }) error {
		return gs.Bring(r.Context(), token(r), r.PathValue("id"), in.Mine)
	}))
	mux.HandleFunc("PUT "+guest+"/packing/{id}/packed", with(a, func(r *http.Request, in struct{ Packed bool }) error {
		return gs.Pack(r.Context(), token(r), r.PathValue("id"), in.Packed)
	}))
	mux.HandleFunc("PUT "+guest+"/polls/{id}/answers", with(a, func(r *http.Request, in map[string]domain.Answer) error {
		return gs.Answer(r.Context(), token(r), r.PathValue("id"), in)
	}))
}
