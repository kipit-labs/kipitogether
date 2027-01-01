package http

import (
	"io"
	"mime"
	"net/http"
	"strconv"
	"time"

	"github.com/kipit-labs/kipitogether/internal/domain"
	"github.com/kipit-labs/kipitogether/internal/usecase/photos"
)

// silentFor is how long the sender of a video's piece may send nothing: their signal is lost, and they start it again.
const silentFor = 30 * time.Second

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
			f, err := ps.File(r.Context(), a.asker(r), r.PathValue("trip"), r.PathValue("id"), small, r.Header.Get("Range"))
			if err != nil {
				a.fail(w, err)
				return
			}
			defer f.Close()
			// One of these, whatever the other app says: the browser takes it as this app's.
			name := "photo-" + r.PathValue("id")
			switch f.Type {
			case "image/png":
				name += ".png"
			case "video/mp4":
				name = "video-" + r.PathValue("id") + ".mp4"
			case "video/quicktime":
				// Said to be an MP4, which it nearly is: Chromium and Firefox play none of its own type.
				f.Type, name = "video/mp4", "video-"+r.PathValue("id")+".mov"
			default:
				f.Type = "image/jpeg"
				name += ".jpg"
			}
			w.Header().Set("Content-Type", f.Type)
			w.Header().Set("Content-Disposition", mime.FormatMediaType("inline", map[string]string{"filename": name}))
			if f.Size >= 0 {
				w.Header().Set("Content-Length", strconv.FormatInt(f.Size, 10))
			}
			// A photo never changes. A day: it doesn't stay long on a device that may not be theirs.
			w.Header().Set("Cache-Control", "private, max-age=86400, immutable")
			w.Header().Set("Accept-Ranges", "bytes")
			if f.Range != "" {
				w.Header().Set("Content-Range", f.Range)
				w.WriteHeader(http.StatusPartialContent)
			}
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

// mountVideos takes the videos among a trip's photos, in pieces: a lost signal loses one piece at most.
func (a *API) mountVideos(mux *http.ServeMux, ps *photos.Service) {
	const all, one = "/api/trips/{trip}/videos", "/api/trips/{trip}/videos/{id}"
	mux.HandleFunc("POST "+all, func(w http.ResponseWriter, r *http.Request) {
		in, err := body[struct {
			Name string
			Size int64
		}](w, r)
		var v domain.VideoUpload
		if err == nil {
			v, err = ps.StartVideo(r.Context(), a.asker(r), r.PathValue("trip"), in.Name, in.Size)
		}
		a.reply(w, http.StatusOK, v, err)
	})
	mux.HandleFunc("PATCH "+one, func(w http.ResponseWriter, r *http.Request) {
		r.Body = heard{r.Body, http.NewResponseController(w)}
		file, done := fileOf(w, r)
		defer done()
		at, err := strconv.ParseInt(r.URL.Query().Get("at"), 10, 64)
		if err != nil {
			a.fail(w, domain.ErrInvalid)
			return
		}
		p, err := ps.SendVideo(r.Context(), a.asker(r), r.PathValue("trip"), r.PathValue("id"), at, file)
		a.reply(w, http.StatusOK, p, err)
	})
	mux.HandleFunc("PUT "+one+"/thumb", func(w http.ResponseWriter, r *http.Request) {
		file, done := fileOf(w, r)
		defer done()
		a.reply(w, http.StatusNoContent, nil, ps.PictureVideo(r.Context(), a.asker(r), r.PathValue("trip"), r.PathValue("id"), file))
	})
	mux.HandleFunc("DELETE "+one, without(a, func(r *http.Request) error {
		return ps.DropVideo(r.Context(), a.asker(r), r.PathValue("trip"), r.PathValue("id"))
	}))
}

// heard is a body that fails once nothing of it came for silentFor.
type heard struct {
	io.ReadCloser
	conn *http.ResponseController
}

func (h heard) Read(b []byte) (int, error) {
	_ = h.conn.SetReadDeadline(time.Now().Add(silentFor)) // not every writer has one
	n, err := h.ReadCloser.Read(b)
	if err != nil { // all of it came: kipitdocs may take longer to answer, and the connection's end would end the call
		_ = h.conn.SetReadDeadline(time.Time{})
	}
	return n, err
}

// fileOf is the file r's body is. done reads the rest: refused before its end, the browser would see a cut connection
// instead of the answer.
func fileOf(w http.ResponseWriter, r *http.Request) (file io.Reader, done func()) {
	body := r.Body
	return http.MaxBytesReader(w, body, domain.MaxFileBytes), func() { _, _ = io.Copy(io.Discard, io.LimitReader(body, domain.MaxFileBytes)) }
}
