package main

// The videos among a trip's photos, sent to kipitdocs in pieces and watched from where one likes.

import (
	"bytes"
	"io"
	"net/http"
	"testing"

	kipitid "github.com/kipit-labs/kipitid/client"
	"github.com/kipit-labs/kipitid/social/spaces"

	"github.com/kipit-labs/kipitogether/internal/domain"
)

func TestJourneyVideos(t *testing.T) {
	w, docs := connected(t), newDocs(t)
	w.k.Allow(kipitid.CallableApp{ID: "my-papers", Name: "Papers", URL: docs.URL, Write: true})
	w.friends("Ana", "Bo", "Cy")
	ana, bo, cy := w.from("sub-ana"), w.from("sub-bo"), w.from("sub-cy")
	trip := newTrip(t, ana, map[string]any{"name": "Vercors", "starts": "2027-06-11", "ends": "2027-06-13", "timeZone": "Europe/Paris"})
	w.join(ana, trip, "bo", spaces.Viewer)
	there := "/api/world/v1/spaces/" + w.k.Spaces()[0].ID
	asked := func(what, path string) {
		t.Helper()
		if docs.asked != what+" "+there+path || docs.pass != (pass{Aud: "my-papers", Sub: "sub-ana", Write: true}) {
			t.Errorf("asked %q with %+v, want %s %s", docs.asked, docs.pass, what, path)
		}
	}

	docs.answer = `{"canAdd":true,"photos":[{"id":"01V","takenAt":"2027-06-12T12:48:00","video":{"seconds":42,"size":120}}],"uploads":[{"id":"01U","name":"a.mov","size":9,"sent":4}]}`
	for who, c := range map[string]*client{"ana": ana, "bo": bo} {
		var l *domain.Photos
		want(t, who, c.do("GET", trip+"/photos", nil, &l), http.StatusOK)
		if v := l.Photos[0].Video; v == nil || *v != (domain.Video{Seconds: 42, Size: 120}) {
			t.Errorf("%s's video %+v", who, v)
		}
		if who == "bo" && l.Uploads != nil || who == "ana" && (len(l.Uploads) != 1 || l.Uploads[0] != (domain.VideoUpload{ID: "01U", Name: "a.mov", Size: 9, Sent: 4})) {
			t.Errorf("%s's uploads %+v", who, l.Uploads)
		}
	}

	docs.answer = `{"id":"01U","name":"a.mov","size":9,"sent":4}`
	var u domain.VideoUpload
	want(t, "start", ana.do("POST", trip+"/videos", map[string]any{"name": "a.mov", "size": 9}, &u), http.StatusOK)
	asked("POST", "/videos")
	if u.Sent != 4 || string(docs.file) != `{"name":"a.mov","size":9,"zone":"Europe/Paris"}` {
		t.Errorf("started %+v with %s", u, docs.file)
	}
	docs.status, docs.answer = http.StatusNoContent, ""
	want(t, "its picture", ana.do("PUT", trip+"/videos/01U/thumb", []byte("small"), nil), http.StatusNoContent)
	asked("PUT", "/videos/01U/thumb")
	piece := bytes.Repeat([]byte("video"), 1_000_000)
	docs.status, docs.answer = 0, `{"sent":7}`
	var p domain.VideoPiece
	want(t, "a piece", ana.do("PATCH", trip+"/videos/01U?at=4", piece, &p), http.StatusOK)
	asked("PATCH", "/videos/01U?at=4")
	if p.Sent != 7 || p.Photo != nil || !bytes.Equal(docs.file, piece) {
		t.Errorf("a piece %+v, %d bytes", p, len(docs.file))
	}
	// Whole, its time is put right as a photo's.
	want(t, "ana's clock", ana.do("PUT", trip+"/photo-clocks/sub-ana", map[string]int{"minutes": 60}, nil), http.StatusNoContent)
	docs.answer = `{"sent":9,"photo":{"id":"01U","by":{"kipitid":"sub-ana","name":"Ana"},"takenAt":"2027-06-12T12:48:00","video":{"seconds":42,"size":9}}}`
	want(t, "the last piece", ana.do("PATCH", trip+"/videos/01U?at=7", []byte("eo"), &p), http.StatusOK)
	if p.Photo == nil || p.Photo.ID != "01U" || p.Photo.TakenAt != "2027-06-12T13:48:00" || p.Photo.Video == nil {
		t.Errorf("the last piece %+v", p.Photo)
	}
	want(t, "from nowhere", ana.do("PATCH", trip+"/videos/01U", []byte("x"), nil), http.StatusBadRequest)
	docs.status, docs.answer = http.StatusNoContent, ""
	want(t, "forget it", ana.do("DELETE", trip+"/videos/01U", nil, nil), http.StatusNoContent)
	asked("DELETE", "/videos/01U")

	// Watched from where it is asked; said to be an MP4, which every browser tries to play.
	docs.status, docs.answer = http.StatusPartialContent, "deo"
	for kind, name := range map[string]string{"video/mp4": "video-01V.mp4", "video/quicktime": "video-01V.mov"} {
		docs.header = map[string]string{"Content-Type": kind, "Content-Range": "bytes 2-4/9"}
		req, err := http.NewRequestWithContext(t.Context(), "GET", bo.base+trip+"/photos/01V/file", nil)
		if err != nil {
			t.Fatal(err)
		}
		req.Header.Set("Range", "bytes=2-4")
		r, err := bo.http.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		got, _ := io.ReadAll(r.Body)
		_ = r.Body.Close()
		if r.StatusCode != http.StatusPartialContent || string(got) != "deo" || docs.part != "bytes=2-4" || r.Header.Get("Content-Range") != "bytes 2-4/9" ||
			r.Header.Get("Content-Type") != "video/mp4" || r.Header.Get("Content-Disposition") != "inline; filename="+name || r.Header.Get("Accept-Ranges") != "bytes" {
			t.Errorf("a part of a %s: %d %q, %v, asked %q", kind, r.StatusCode, got, r.Header, docs.part)
		}
	}
	docs.header = nil

	docs.asked = ""
	for _, r := range []struct {
		method, path string
		body         any
	}{{"POST", "/videos", map[string]any{"name": "a.mov", "size": 9}}, {"PATCH", "/videos/01U?at=0", []byte("x")}, {"PUT", "/videos/01U/thumb", []byte("x")}, {"DELETE", "/videos/01U", nil}} {
		want(t, "a viewer, "+r.method, bo.do(r.method, trip+r.path, r.body, nil), http.StatusForbidden, "forbidden_role")
		want(t, "not in it, "+r.method, cy.do(r.method, trip+r.path, r.body, nil), http.StatusNotFound, "not_found")
	}
	if docs.asked != "" {
		t.Errorf("asked %q all the same", docs.asked)
	}
	for _, c := range []struct {
		status, get int
		code        string
	}{
		{http.StatusBadRequest, http.StatusBadRequest, "video_refused"},
		{http.StatusConflict, http.StatusServiceUnavailable, "app_away"}, // another piece is coming: try again
		{http.StatusNotFound, http.StatusNotFound, "not_found"},
		{http.StatusBadGateway, http.StatusServiceUnavailable, "app_away"},
	} {
		docs.status = c.status
		want(t, "a piece, "+http.StatusText(c.status), ana.do("PATCH", trip+"/videos/01U?at=0", piece, nil), c.get, c.code)
	}
}
