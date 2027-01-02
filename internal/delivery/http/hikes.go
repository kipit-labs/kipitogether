package http

import (
	"mime"
	"net/http"
	"strings"

	"github.com/kipit-labs/kipitrip/internal/domain"
	"github.com/kipit-labs/kipitrip/internal/usecase/hikes"
)

// mountHikes serves the hikes of a trip's plan, and those its members recorded and show it: copies of kipitrek's, which their
// owners send.
func (a *api) mountHikes(mux *http.ServeMux) {
	hs := a.Hikes
	mux.HandleFunc("POST "+group+"/hikes", func(w http.ResponseWriter, r *http.Request) {
		var in hikes.New
		if a.readCopy(w, r, &in) {
			me, trip, _ := at(r)
			id, err := hs.Add(r.Context(), me, trip, in)
			a.Reply(w, http.StatusCreated, map[string]string{"id": id}, err)
		}
	})
	const planned = group + "/events/{id}/hike"
	mux.HandleFunc("GET "+planned, getting(a, func(r *http.Request) (domain.Hike, error) {
		me, trip, id := at(r)
		return hs.Get(r.Context(), me, trip, id)
	}))
	mux.HandleFunc("PUT "+planned, func(w http.ResponseWriter, r *http.Request) {
		var in domain.Hike
		if a.readCopy(w, r, &in) {
			me, trip, id := at(r)
			a.Reply(w, http.StatusNoContent, nil, hs.Update(r.Context(), me, trip, id, in))
		}
	})
	mux.HandleFunc("GET "+planned+".gpx", func(w http.ResponseWriter, r *http.Request) {
		me, trip, id := at(r)
		name, file, err := hs.GPX(r.Context(), me, trip, id)
		if err != nil {
			a.Fail(w, err)
			return
		}
		w.Header().Set("Content-Type", "application/gpx+xml")
		w.Header().Set("Content-Disposition", mime.FormatMediaType("attachment", map[string]string{"filename": fileName(name) + ".gpx"}))
		_, _ = w.Write(file)
	})
	const walks, walk = group + "/walks", group + "/walks/{id}"
	mux.HandleFunc("GET "+walks, getting(a, func(r *http.Request) ([]domain.Walk, error) {
		me, trip, _ := at(r)
		return hs.Walks(r.Context(), me, trip)
	}))
	mux.HandleFunc("GET "+walk, getting(a, func(r *http.Request) (domain.Walk, error) {
		me, trip, id := at(r)
		return hs.Walk(r.Context(), me, trip, id)
	}))
	mux.HandleFunc("PUT "+walk, func(w http.ResponseWriter, r *http.Request) {
		var in domain.Walk
		if a.readCopy(w, r, &in) {
			me, trip, id := at(r)
			in.ID = id
			a.Reply(w, http.StatusNoContent, nil, hs.Show(r.Context(), me, trip, in))
		}
	})
	mux.HandleFunc("DELETE "+walk, without(a, func(r *http.Request) error {
		me, trip, id := at(r)
		return hs.Hide(r.Context(), me, trip, id)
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
