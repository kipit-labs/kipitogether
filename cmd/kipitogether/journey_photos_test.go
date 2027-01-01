package main

// A trip's photos, asked of kipitdocs as the person: fakeDocs answers as its /api/world/v1 does.

import (
	"bytes"
	"net/http"
	"testing"

	kipitid "github.com/kipit-labs/kipitid/client"
	"github.com/kipit-labs/kipitid/social/spaces"

	"github.com/kipit-labs/kipitogether/internal/domain"
)

func TestJourneyPhotos(t *testing.T) {
	w, docs := connected(t), newDocs(t)
	w.k.Allow(kipitid.CallableApp{ID: "my-papers", Name: "Papers", URL: docs.URL, Write: true})
	w.friends("Ana", "Bo", "Cy")
	ana, bo, cy := w.from("sub-ana"), w.from("sub-bo"), w.from("sub-cy")
	trip := newTrip(t, ana, map[string]any{"name": "Vercors", "starts": "2027-06-11", "ends": "2027-06-13"})
	w.join(ana, trip, "bo", spaces.Viewer)
	space := "/api/world/v1/spaces/" + w.k.Spaces()[0].ID
	there := space + "/photos"

	// kipitdocs may not know yet that Bo only looks: this app does.
	docs.answer = `{"canAdd":true,"photos":[{"id":"01P","by":{"kipitid":"sub-ana","name":"Ana"},"takenAt":"2027-06-12T12:48:00","width":4,"height":3,"likes":2,"liked":true,"canDelete":true}],"more":true}`
	for who, c := range map[string]*client{"sub-ana": ana, "sub-bo": bo} {
		var l *domain.Photos
		want(t, who, c.do("GET", trip+"/photos", nil, &l), http.StatusOK)
		if l == nil || l.CanAdd != (who == "sub-ana") || !l.CanLike || !l.More || len(l.Photos) != 1 {
			t.Fatalf("%s's photos %+v", who, l)
		}
		if p := l.Photos[0]; p.ID != "01P" || p.By == nil || *p.By != (domain.PhotoBy{Kipitid: "sub-ana", Name: "Ana"}) || p.TakenAt != "2027-06-12T12:48:00" ||
			p.Width != 4 || p.Height != 3 || p.Likes != 2 || !p.Liked || !p.CanDelete {
			t.Errorf("%s's photo %+v", who, p)
		}
		if docs.asked != "GET "+there || docs.pass != (pass{Aud: "my-papers", Sub: who}) {
			t.Errorf("asked %q with %+v", docs.asked, docs.pass)
		}
	}

	// A photo goes through as it is, both ways.
	file := bytes.Repeat([]byte("\xff\xd8\xff"), 1_000_000)
	docs.status, docs.answer = http.StatusCreated, `{"id":"01P"}`
	var p domain.Photo
	want(t, "add", ana.do("POST", trip+"/photos", file, &p), http.StatusCreated)
	if p.ID != "01P" || docs.asked != "POST "+there || docs.pass != (pass{Aud: "my-papers", Sub: "sub-ana", Write: true}) || !bytes.Equal(docs.file, file) {
		t.Errorf("added %+v: %q, %d bytes, with %+v", p, docs.asked, len(docs.file), docs.pass)
	}
	want(t, "a paper that is one", ana.do("POST", trip+"/papers/01D/photo", nil, &p), http.StatusCreated)
	if docs.asked != "POST "+space+"/documents/01D/photo" || !docs.pass.Write {
		t.Errorf("asked %q with %+v", docs.asked, docs.pass)
	}
	docs.status, docs.answer = 0, string(file)
	for _, what := range []string{"file", "thumb"} {
		r := bo.do("GET", trip+"/photos/01P/"+what, nil, nil)
		want(t, what, r, http.StatusOK)
		if !bytes.Equal(r.body, file) || r.header.Get("Content-Type") != "image/jpeg" ||
			r.header.Get("Content-Disposition") != "inline; filename=photo-01P.jpg" || docs.asked != "GET "+there+"/01P/"+what {
			t.Errorf("%s: %d bytes of %q, asked %q", what, len(r.body), r.header.Get("Content-Type"), docs.asked)
		}
	}

	docs.status, docs.answer = http.StatusNoContent, ""
	for _, c := range []struct {
		who          *client
		method, path string
	}{{bo, "PUT", "/01P/like"}, {bo, "DELETE", "/01P/like"}, {ana, "DELETE", "/01P"}} {
		want(t, c.method+c.path, c.who.do(c.method, trip+"/photos"+c.path, nil, nil), http.StatusNoContent)
		if docs.asked != c.method+" "+there+c.path || !docs.pass.Write {
			t.Errorf("asked %q with %+v", docs.asked, docs.pass)
		}
	}

	// Refused here, before anything is asked.
	docs.asked = ""
	for _, r := range [][2]string{{"POST", "/photos"}, {"POST", "/papers/01D/photo"}, {"DELETE", "/photos/01P"}} {
		want(t, "a viewer, "+r[0]+r[1], bo.do(r[0], trip+r[1], nil, nil), http.StatusForbidden, "forbidden_role")
	}
	for _, r := range [][2]string{{"GET", "/photos"}, {"POST", "/photos"}, {"POST", "/papers/01D/photo"}, {"GET", "/photos/01P/file"}, {"GET", "/photos/01P/thumb"},
		{"PUT", "/photos/01P/like"}, {"DELETE", "/photos/01P/like"}, {"DELETE", "/photos/01P"}} {
		want(t, "not in it, "+r[0]+r[1], cy.do(r[0], trip+r[1], nil, nil), http.StatusNotFound, "not_found")
	}
	if docs.asked != "" {
		t.Errorf("asked %q all the same", docs.asked)
	}

	for _, c := range []struct {
		status, add int
		code        string
	}{
		{http.StatusBadRequest, http.StatusBadRequest, "photo_refused"},
		{http.StatusNotFound, http.StatusNotFound, "not_found"},
		{http.StatusForbidden, http.StatusForbidden, "forbidden_role"},
		{http.StatusBadGateway, http.StatusServiceUnavailable, "app_away"},
	} {
		docs.status = c.status
		want(t, http.StatusText(c.status), ana.do("POST", trip+"/photos", file, nil), c.add, c.code)
		if c.status != http.StatusBadRequest {
			want(t, "its file, "+http.StatusText(c.status), ana.do("GET", trip+"/photos/01P/file", nil, nil), c.add, c.code)
		}
	}
	var l *domain.Photos
	docs.status = http.StatusNotFound // or a kipitdocs older than photos
	want(t, "none there", ana.do("GET", trip+"/photos", nil, &l), http.StatusOK)
	if l != nil {
		t.Errorf("none there: %+v", l)
	}
	// Last: docs may still be reading it once it is refused.
	want(t, "too big", ana.do("POST", trip+"/photos", make([]byte, domain.MaxFileBytes+1), nil), http.StatusBadRequest, "photo_refused")
}
