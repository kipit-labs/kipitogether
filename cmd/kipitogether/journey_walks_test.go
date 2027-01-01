package main

// The hikes recorded in kipitrek that a trip's members show it, and the photos' clocks set right: servers here answer as
// kipitrek's and kipitdocs's /api/world/v1 do.

import (
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	kipitid "github.com/kipit-labs/kipitid/client"
	"github.com/kipit-labs/kipitid/social/spaces"

	"github.com/kipit-labs/kipitogether/internal/domain"
)

func TestJourneyWalks(t *testing.T) {
	w := connected(t)
	started := "2027-06-12T07:00:00Z"
	var asked string
	var as pass
	trek := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api/world/v1/app" {
			_, _ = io.WriteString(w, `{"app":"kipitrek"}`)
			return
		}
		asked, as = r.Method+" "+r.URL.RequestURI(), passOf(r)
		walk := `{"id":"w1","name":"Lac du Merle","startedAt":"` + started + `","durationS":28800,"distanceM":14200,"elevationGainM":1050`
		switch r.URL.Path {
		case "/api/world/v1/walks":
			_, _ = io.WriteString(w, "["+walk+"}]")
		case "/api/world/v1/walks/w1":
			_, _ = io.WriteString(w, walk+`,"track":[[[5.5,44.8,0,0],[5.51,44.81,28800,14200]]]}`)
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	t.Cleanup(trek.Close)
	w.k.Allow(kipitid.CallableApp{ID: "my-hikes", Name: "Hikes", URL: trek.URL})
	w.friends("Ana", "Bo", "Cy", "Di")
	ana, bo, cy, di := w.from("sub-ana"), w.from("sub-bo"), w.from("sub-cy"), w.from("sub-di")
	trip := newTrip(t, ana, map[string]any{"name": "Vercors", "starts": "2027-06-11", "ends": "2027-06-13", "timeZone": "Europe/Paris"})
	w.join(ana, trip, "bo", spaces.Editor)
	w.join(ana, trip, "cy", spaces.Viewer)

	// Only the trip's days are asked for, where it is.
	var mine []domain.Walk
	want(t, "bo's", bo.do("GET", trip+"/my-walks", nil, &mine), http.StatusOK)
	if len(mine) != 1 || mine[0].ID != "w1" || as != (pass{Aud: "my-hikes", Sub: "sub-bo"}) ||
		asked != "GET /api/world/v1/walks?from=2027-06-10T22%3A00%3A00Z&to=2027-06-13T22%3A00%3A00Z" {
		t.Fatalf("%+v, asked %q with %+v", mine, asked, as)
	}
	mine = nil
	want(t, "a viewer's", cy.do("GET", trip+"/my-walks", nil, nil), http.StatusForbidden, "forbidden_role")
	undated := newTrip(t, ana, map[string]any{"name": "Some day"})
	want(t, "without dates", ana.do("GET", undated+"/my-walks", nil, &mine), http.StatusOK)
	if mine != nil {
		t.Errorf("to offer %+v", mine)
	}

	shown := func(what string, n int) []domain.Walk {
		t.Helper()
		var ws []domain.Walk
		want(t, what, cy.do("GET", trip+"/walks", nil, &ws), http.StatusOK)
		if len(ws) != n {
			t.Fatalf("%s: %+v", what, ws)
		}
		return ws
	}
	shown("nobody showed any", 0)
	want(t, "show", bo.do("PUT", trip+"/walks/w1", nil, nil), http.StatusNoContent)
	want(t, "show again", bo.do("PUT", trip+"/walks/w1", nil, nil), http.StatusNoContent)
	if got := shown("bo's", 1)[0]; got.Name != "Lac du Merle" || got.Owner != w.idOf("sub-bo") || got.DistanceM != 14200 || got.Track != nil {
		t.Errorf("shown %+v", got)
	}
	var one domain.Walk
	want(t, "its track", cy.do("GET", trip+"/walks/w1", nil, &one), http.StatusOK)
	if len(one.Track) != 1 || one.Track[0][1] != [4]float64{5.51, 44.81, 28800, 14200} {
		t.Errorf("track %+v", one.Track)
	}

	want(t, "a viewer shows", cy.do("PUT", trip+"/walks/w1", nil, nil), http.StatusForbidden, "forbidden_role")
	want(t, "a viewer hides bo's", cy.do("DELETE", trip+"/walks/w1", nil, nil), http.StatusForbidden, "forbidden_role")
	want(t, "no such walk", bo.do("PUT", trip+"/walks/w2", nil, nil), http.StatusNotFound, "not_found")
	for _, r := range [][2]string{{"GET", "/walks"}, {"GET", "/my-walks"}, {"GET", "/walks/w1"}, {"PUT", "/walks/w1"}, {"DELETE", "/walks/w1"}} {
		want(t, "not in it, "+r[0]+r[1], di.do(r[0], trip+r[1], nil, nil), http.StatusNotFound, "not_found")
	}
	want(t, "through another trip", di.do("GET", newTrip(t, di, map[string]any{"name": "Mine"})+"/walks/w1", nil, nil), http.StatusNotFound, "not_found")

	// Whoever recorded it takes it back, whatever they may do now; an owner any.
	w.join(ana, trip, "bo", spaces.Viewer)
	want(t, "bo hides", bo.do("DELETE", trip+"/walks/w1", nil, nil), http.StatusNoContent)
	shown("hidden", 0)
	w.join(ana, trip, "bo", spaces.Editor)
	want(t, "show", bo.do("PUT", trip+"/walks/w1", nil, nil), http.StatusNoContent)
	want(t, "ana hides", ana.do("DELETE", trip+"/walks/w1", nil, nil), http.StatusNoContent)

	started = "2027-06-20T07:00:00Z"
	want(t, "another day's", bo.do("PUT", trip+"/walks/w1", nil, nil), http.StatusNotFound, "not_found")
	shown("another day's", 0)

	// Out of the trip, so are their walks: they say where that person was.
	started = "2027-06-12T07:00:00Z"
	want(t, "show", bo.do("PUT", trip+"/walks/w1", nil, nil), http.StatusNoContent)
	shown("before bo leaves", 1)
	want(t, "bo taken out", ana.do("DELETE", trip+"/members/"+w.idOf("sub-bo"), nil, nil), http.StatusNoContent)
	shown("after", 0)
}

func TestJourneyPhotoClocks(t *testing.T) {
	w, docs := connected(t), newDocs(t)
	w.k.Allow(kipitid.CallableApp{ID: "my-papers", Name: "Papers", URL: docs.URL, Write: true})
	w.friends("Ana", "Bo", "Cy")
	ana, bo, cy := w.from("sub-ana"), w.from("sub-bo"), w.from("sub-cy")
	trip := newTrip(t, ana, map[string]any{"name": "Vercors"})
	w.join(ana, trip, "bo", spaces.Viewer)
	docs.answer = `{"canAdd":true,"photos":[{"id":"1","by":{"kipitid":"sub-bo"},"takenAt":"2027-06-12T00:30:00"},{"id":"2","by":{"kipitid":"sub-bo"},"takenAt":""},
		{"id":"3","by":{"kipitid":"sub-ana"},"takenAt":"2027-06-12T00:30:00"},{"id":"4","takenAt":"2027-06-12T00:30:00"}]}`
	set := func(c *client, who string, minutes int) response {
		return c.do("PUT", trip+"/photo-clocks/"+who, map[string]any{"minutes": minutes}, nil)
	}
	times := func(what string, first string, shift int) {
		t.Helper()
		var l domain.Photos
		want(t, what, ana.do("GET", trip+"/photos", nil, &l), http.StatusOK)
		if p := l.Photos; p[0].TakenAt != first || p[0].Shift != shift || p[1].TakenAt != "" || p[1].Shift != 0 || p[2].TakenAt != "2027-06-12T00:30:00" || p[3].Shift != 0 {
			t.Errorf("%s: %+v", what, p)
		}
	}
	times("as they came", "2027-06-12T00:30:00", 0)
	want(t, "bo's own", set(bo, "sub-bo", -60), http.StatusNoContent)
	times("an hour earlier", "2027-06-11T23:30:00", -60)
	want(t, "an owner", set(ana, "sub-bo", 120), http.StatusNoContent)
	times("two later", "2027-06-12T02:30:00", 120)
	one := docs.answer
	docs.answer = `{"id":"5","by":{"kipitid":"sub-bo"},"takenAt":"2027-06-12T10:00:00"}`
	var p domain.Photo
	want(t, "one more", ana.do("POST", trip+"/photos", []byte("x"), &p), http.StatusCreated)
	if p.TakenAt != "2027-06-12T12:00:00" {
		t.Errorf("one more %+v", p)
	}
	docs.answer = one
	want(t, "back", set(bo, "sub-bo", 0), http.StatusNoContent)
	times("back", "2027-06-12T00:30:00", 0)

	want(t, "someone else's", set(bo, "sub-ana", 60), http.StatusForbidden, "forbidden_role")
	want(t, "too far", set(ana, "sub-bo", 1441), http.StatusBadRequest)
	want(t, "not in it", set(cy, "sub-cy", 60), http.StatusNotFound, "not_found")
}
