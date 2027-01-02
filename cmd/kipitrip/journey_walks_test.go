package main

// The hikes recorded in kipitrek that a trip's members show it, and the photos' clocks set right.

import (
	"maps"
	"net/http"
	"testing"

	"github.com/kipit-labs/kipitid/client/backend/backendtest"
	"github.com/kipit-labs/kipitid/social/spaces"

	"github.com/kipit-labs/kipitrip/internal/domain"
)

func TestJourneyWalks(t *testing.T) {
	w := newTestApp(t)
	c := w.friends("ana", "bo", "cy", "di")
	ana, bo, cy, di := c[0], c[1], c[2], c[3]
	trip := w.trip(ana, "Vercors", days{"2027-06-11", "2027-06-13", "Europe/Paris"}, "bo", "cy:viewer")
	walk := func(started string) map[string]any {
		return map[string]any{"id": "other", "owner": "ana", "name": "Lac du Merle", "startedAt": started, "durationS": 28800, "distanceM": 14200,
			"elevationGainM": 1050, "track": [][][]float64{{{5.5, 44.8, 0, 0}, {5.51, 44.81, 28800, 14200}}}}
	}
	during := walk("2027-06-12T07:00:00Z")
	show := func(c *client, body any) backendtest.Response { return c.Do("PUT", trip+"/walks/w1", body, nil) }

	shown := func(what string, n int) []domain.Walk {
		t.Helper()
		var ws []domain.Walk
		want(t, what, cy.Do("GET", trip+"/walks", nil, &ws), http.StatusOK)
		if len(ws) != n {
			t.Fatalf("%s: %+v", what, ws)
		}
		return ws
	}
	shown("nobody showed any", 0)
	want(t, "show", show(bo, during), http.StatusNoContent)
	want(t, "show again", show(bo, during), http.StatusNoContent)
	if got := shown("bo's", 1)[0]; got.ID != "w1" || got.Name != "Lac du Merle" || got.Owner != "bo" || got.DistanceM != 14200 || got.Track != nil {
		t.Errorf("shown %+v", got)
	}
	var one domain.Walk
	want(t, "its track", cy.Do("GET", trip+"/walks/w1", nil, &one), http.StatusOK)
	if len(one.Track) != 1 || one.Track[0][1] != [4]float64{5.51, 44.81, 28800, 14200} {
		t.Errorf("track %+v", one.Track)
	}

	want(t, "ana takes bo's for hers", show(ana, during), http.StatusForbidden)
	want(t, "a viewer shows", show(cy, during), http.StatusForbidden, "forbidden_role")
	want(t, "a viewer hides bo's", cy.Do("DELETE", trip+"/walks/w1", nil, nil), http.StatusForbidden, "forbidden_role")
	for _, r := range [][2]string{{"GET", "/walks"}, {"GET", "/walks/w1"}, {"PUT", "/walks/w1"}, {"DELETE", "/walks/w1"}} {
		want(t, "not in it, "+r[0]+r[1], di.Do(r[0], trip+r[1], during, nil), http.StatusNotFound, "not_found")
	}
	want(t, "through another trip", di.Do("GET", w.trip(di, "Mine", days{})+"/walks/w1", nil, nil), http.StatusNotFound, "not_found")

	// Whoever recorded it takes it back, whatever they may do now; an owner any.
	w.in(ana, trip, "bo", spaces.Viewer)
	want(t, "bo hides", bo.Do("DELETE", trip+"/walks/w1", nil, nil), http.StatusNoContent)
	shown("hidden", 0)
	w.in(ana, trip, "bo", spaces.Editor)
	want(t, "show", show(bo, during), http.StatusNoContent)
	want(t, "ana hides", ana.Do("DELETE", trip+"/walks/w1", nil, nil), http.StatusNoContent)

	// Only the trip's days, where it is.
	for when, status := range map[string]int{"2027-06-10T21:59:59Z": 400, "2027-06-10T22:00:00Z": 204, "2027-06-13T21:59:59Z": 204, "2027-06-13T22:00:00Z": 400} {
		want(t, when, show(bo, walk(when)), status)
	}
	want(t, "another day's", show(bo, walk("2027-06-20T07:00:00Z")), http.StatusBadRequest, "walk_not_during")
	want(t, "without dates", ana.Do("PUT", w.trip(ana, "Some day", days{})+"/walks/w1", during, nil), http.StatusBadRequest, "walk_not_during")
	for what, change := range map[string]map[string]any{"no name": {"name": ""}, "less than nothing": {"durationS": -1}, "off the earth": {"track": [][][]float64{{{5, 91, 0, 0}}}}} {
		bad := maps.Clone(during)
		maps.Copy(bad, change)
		want(t, what, show(bo, bad), http.StatusBadRequest, "invalid_hike")
	}
	want(t, "no JSON", show(bo, "{"), http.StatusBadRequest, "invalid")

	// Out of the trip, so are their walks: they say where that person was.
	shown("before bo leaves", 1)
	w.out(trip, "bo")
	shown("after", 0)
}

func TestJourneyPhotoClocks(t *testing.T) {
	w := newTestApp(t)
	c := w.friends("ana", "bo", "cy")
	ana, bo, cy := c[0], c[1], c[2]
	trip := w.trip(ana, "Vercors", days{}, "bo:viewer")
	set := func(c *client, who string, minutes int) backendtest.Response {
		return c.Do("PUT", trip+"/photo-clocks/"+who, map[string]any{"minutes": minutes}, nil)
	}
	are := func(what string, clocks map[string]int) {
		t.Helper()
		var got map[string]int
		want(t, what, ana.Do("GET", trip+"/photo-clocks", nil, &got), http.StatusOK)
		if !maps.Equal(got, clocks) {
			t.Errorf("%s: %v, want %v", what, got, clocks)
		}
	}
	are("as they came", map[string]int{})
	want(t, "bo's own", set(bo, "bo", -60), http.StatusNoContent)
	are("an hour earlier", map[string]int{"bo": -60})
	want(t, "an owner", set(ana, "bo", 120), http.StatusNoContent)
	are("two later", map[string]int{"bo": 120})
	want(t, "back", set(bo, "bo", 0), http.StatusNoContent)
	are("back", map[string]int{})

	want(t, "someone else's", set(bo, "ana", 60), http.StatusForbidden, "forbidden_role")
	want(t, "too far", set(ana, "bo", 1441), http.StatusBadRequest, "invalid_clock")
	want(t, "not in it", set(cy, "cy", 60), http.StatusNotFound, "not_found")
	want(t, "not in it, reads", cy.Do("GET", trip+"/photo-clocks", nil, nil), http.StatusNotFound, "not_found")
}
