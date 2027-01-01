package http

import (
	"io"
	"mime"
	"net/http"
	"strconv"

	"github.com/kipit-labs/kipitogether/internal/domain"
	"github.com/kipit-labs/kipitogether/internal/usecase/photos"
)

// mountPhotos serves a trip's photos, kipitdocs's: null when there are none to show.
func (a *API) mountPhotos(mux *http.ServeMux, ps *photos.Service) {
	const all, one = "/api/trips/{trip}/photos", "/api/trips/{trip}/photos/{id}"
	mux.HandleFunc("GET "+all, func(w http.ResponseWriter, r *http.Request) {
		p, err := ps.Of(r.Context(), a.asker(r), r.PathValue("trip"))
		a.reply(w, http.StatusOK, p, err)
	})
	// The body is the photo itself: it goes through to kipitdocs, never kept here.
	mux.HandleFunc("POST "+all, func(w http.ResponseWriter, r *http.Request) {
		file, done := fileOf(w, r)
		defer done()
		p, err := ps.Add(r.Context(), a.asker(r), r.PathValue("trip"), file)
		a.reply(w, http.StatusCreated, p, err)
	})
	mux.HandleFunc("POST /api/trips/{trip}/papers/{id}/photo", func(w http.ResponseWriter, r *http.Request) {
		p, err := ps.FromPaper(r.Context(), a.asker(r), r.PathValue("trip"), r.PathValue("id"))
		a.reply(w, http.StatusCreated, p, err)
	})
	file := func(small bool) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			f, err := ps.File(r.Context(), a.asker(r), r.PathValue("trip"), r.PathValue("id"), small)
			if err != nil {
				a.fail(w, err)
				return
			}
			defer f.Close()
			// One of the two, whatever the other app says: the browser takes it as this app's.
			ext := ".png"
			if f.Type != "image/png" {
				f.Type, ext = "image/jpeg", ".jpg"
			}
			w.Header().Set("Content-Type", f.Type)
			w.Header().Set("Content-Disposition", mime.FormatMediaType("inline", map[string]string{"filename": "photo-" + r.PathValue("id") + ext}))
			if f.Size >= 0 {
				w.Header().Set("Content-Length", strconv.FormatInt(f.Size, 10))
			}
			// A photo never changes. A day: it doesn't stay long on a device that may not be theirs.
			w.Header().Set("Cache-Control", "private, max-age=86400, immutable")
			_, _ = io.Copy(w, f)
		}
	}
	mux.HandleFunc("GET "+one+"/file", file(false))
	mux.HandleFunc("GET "+one+"/thumb", file(true))
	like := func(like bool) http.HandlerFunc {
		return without(a, func(r *http.Request) error {
			return ps.Like(r.Context(), a.asker(r), r.PathValue("trip"), r.PathValue("id"), like)
		})
	}
	mux.HandleFunc("PUT "+one+"/like", like(true))
	mux.HandleFunc("DELETE "+one+"/like", like(false))
	mux.HandleFunc("PUT /api/trips/{trip}/photo-clocks/{kipitid}", with(a, func(r *http.Request, in struct{ Minutes int }) error {
		return ps.SetClock(r.Context(), a.asker(r), r.PathValue("trip"), r.PathValue("kipitid"), in.Minutes)
	}))
	mux.HandleFunc("DELETE "+one, without(a, func(r *http.Request) error {
		return ps.Delete(r.Context(), a.asker(r), r.PathValue("trip"), r.PathValue("id"))
	}))
}

// fileOf is the file r's body is. done reads the rest: refused before its end, the browser would see a cut connection
// instead of the answer.
func fileOf(w http.ResponseWriter, r *http.Request) (file io.Reader, done func()) {
	body := r.Body
	return http.MaxBytesReader(w, body, domain.MaxFileBytes), func() { _, _ = io.Copy(io.Discard, io.LimitReader(body, domain.MaxFileBytes)) }
}
