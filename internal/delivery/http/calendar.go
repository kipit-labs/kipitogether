package http

import (
	"net/http"
	"strings"

	"github.com/kipit-labs/kipitid/client/backend"
)

// mountCalendar serves the secret of the person's calendar link, "" while they have none, and what is behind it: the secret
// is the only key.
func (a *api) mountCalendar(mux *http.ServeMux) {
	cs := a.Calendar
	type link struct {
		Token string `json:"token"`
	}
	mux.HandleFunc("GET /api/me/calendar", getting(a, func(r *http.Request) (link, error) {
		token, err := cs.Token(r.Context(), backend.Person(r.Context()))
		return link{token}, err
	}))
	mux.HandleFunc("POST /api/me/calendar", getting(a, func(r *http.Request) (link, error) {
		token, err := cs.Make(r.Context(), backend.Person(r.Context()))
		return link{token}, err
	}))
	mux.HandleFunc("DELETE /api/me/calendar", without(a, func(r *http.Request) error {
		return cs.Remove(r.Context(), backend.Person(r.Context()))
	}))
	mux.HandleFunc("GET /api/public/calendar/{token}", func(w http.ResponseWriter, r *http.Request) {
		feed, err := cs.Feed(r.Context(), strings.TrimSuffix(r.PathValue("token"), ".ics"))
		if err != nil {
			a.Fail(w, err)
			return
		}
		w.Header().Set("Content-Type", "text/calendar; charset=utf-8")
		_, _ = w.Write([]byte(feed))
	})
}
