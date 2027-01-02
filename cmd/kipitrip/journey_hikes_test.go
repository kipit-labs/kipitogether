package main

// A hike planned in kipitrek, put in a trip's plan by whose it is.

import (
	"net/http"
	"slices"
	"strings"
	"testing"

	"github.com/kipit-labs/kipitrip/internal/domain"
)

// planned is a hike as kipitrek gives it to whose it is.
func planned(name string) map[string]any {
	return map[string]any{"id": "h1", "name": name, "distanceM": 14200, "elevationGainM": 1050, "elevationLossM": 1050, "maxEleM": 2086.4,
		"walkS": 22500, "near": []float64{5.51, 44.81}, "profile": [][]float64{{0, 1100}, {7100, 2086}, {14200, 1100}},
		"track": [][][]float64{{{5.5, 44.8, 1100}, {5.51, 44.81, 2086.4}}, {{5.52, 44.82}, {5.5, 44.8}}}}
}

// hikesIn are the events of a trip that are hikes, as c reads them.
func hikesIn(t *testing.T, c *client, trip string) []domain.Event {
	t.Helper()
	return slices.DeleteFunc(read(t, c, trip).Events, func(e domain.Event) bool { return e.Hike == nil })
}

func TestJourneyHikes(t *testing.T) {
	w := newTestApp(t)
	c := w.friends("ana", "bo", "cy")
	ana, bo, cy := c[0], c[1], c[2]
	trip := w.trip(ana, "Vercors", days{"2027-06-11", "2027-06-13", ""}, "bo:viewer")

	hike := planned("Grand Veymont & back")
	hike["owner"] = "bo" // it is whoever adds it's
	body := map[string]any{"hike": hike, "day": 2, "starts": "09:00", "ends": "15:15"}
	event := trip + "/events/" + add(t, ana, trip+"/hikes", body)
	got := hikesIn(t, bo, trip)
	if len(got) != 1 || got[0].Title != "Grand Veymont & back" || got[0].Day != 2 || got[0].Starts != "09:00" || got[0].Ends != "15:15" {
		t.Fatalf("bo sees %+v", got)
	}
	if h := got[0].Hike; h.ID != "h1" || h.Owner != "ana" || h.DistanceM != 14200 || *h.MaxEleM != 2086.4 || len(h.Profile) != 3 || h.Near != [2]float64{5.51, 44.81} || h.Track != nil {
		t.Errorf("bo's hike %+v", h)
	}

	// Its owner brings it up to date, and nobody else, nor by another.
	route := func(name string) {
		t.Helper()
		var h domain.Hike
		want(t, "bo's route", bo.Do("GET", event+"/hike", nil, &h), http.StatusOK)
		if h.Name != name || h.Owner != "ana" || len(h.Track) != 2 || len(h.Track[1][0]) != 2 {
			t.Errorf("bo's route %+v, want %s", h, name)
		}
	}
	route("Grand Veymont & back")
	want(t, "bo changes it", bo.Do("PUT", event+"/hike", planned("Mine"), nil), http.StatusForbidden)
	other := planned("Another")
	other["id"] = "h2"
	want(t, "another in its place", ana.Do("PUT", event+"/hike", other, nil), http.StatusForbidden)
	want(t, "ana changes it", ana.Do("PUT", event+"/hike", planned("Grand Veymont"), nil), http.StatusNoContent)
	route("Grand Veymont")

	file := bo.Do("GET", event+"/hike.gpx", nil, nil)
	want(t, "file", file, http.StatusOK)
	if at := file.Header.Get("Content-Disposition"); at != `attachment; filename="Grand Veymont.gpx"` {
		t.Errorf("named %s", at)
	}
	if s := file.String(); strings.Count(s, "<trkseg>") != 2 || !strings.Contains(s, `<trkpt lat="44.81" lon="5.51"><ele>2086.4</ele></trkpt>`) || !strings.Contains(s, "<name>Grand Veymont</name>") {
		t.Errorf("file %s", s)
	}

	// Editing the event keeps its hike, and nobody brings one in that way.
	edit := map[string]any{"title": "Up we go", "day": 3, "version": 1, "hike": map[string]any{"id": "x", "name": "Fake"}}
	want(t, "edit", ana.Do("PUT", event, edit, nil), http.StatusNoContent)
	add(t, ana, trip+"/events", map[string]any{"title": "No", "day": 1, "hike": map[string]any{"id": "x"}})
	if got := hikesIn(t, bo, trip); len(got) != 1 || got[0].Title != "Up we go" || got[0].Hike.Name != "Grand Veymont" {
		t.Errorf("edited %+v", got)
	}

	// What kipitrek never sends.
	for what, change := range map[string]map[string]any{
		"no id": {"id": ""}, "a long id": {"id": strings.Repeat("x", 65)}, "no name": {"name": ""}, "a long name": {"name": strings.Repeat("x", 201)},
		"less than nothing": {"distanceM": -1}, "nowhere near": {"near": []float64{5, 91}}, "a point without a place": {"track": [][][]float64{{{5}}}},
		"a point of four": {"track": [][][]float64{{{5, 44, 1, 1}}}}, "off the earth": {"track": [][][]float64{{{181, 44}}}},
	} {
		h := planned("x")
		for k, v := range change {
			h[k] = v
		}
		want(t, what, ana.Do("POST", trip+"/hikes", map[string]any{"hike": h, "day": 1}, nil), http.StatusBadRequest, "invalid_hike")
		want(t, what+", changed", ana.Do("PUT", event+"/hike", h, nil), map[bool]int{true: http.StatusForbidden, false: http.StatusBadRequest}[change["id"] != nil])
	}
	want(t, "a wrong day", ana.Do("POST", trip+"/hikes", map[string]any{"hike": planned("x"), "day": -1}, nil), http.StatusBadRequest, "invalid_day")
	want(t, "no JSON", ana.Do("POST", trip+"/hikes", "{", nil), http.StatusBadRequest, "invalid")
	want(t, "no JSON, changed", ana.Do("PUT", event+"/hike", "{", nil), http.StatusBadRequest, "invalid")

	want(t, "a viewer adds", bo.Do("POST", trip+"/hikes", body, nil), http.StatusForbidden, "forbidden_role")
	for _, path := range []string{event + "/hike", event + "/hike.gpx"} {
		want(t, "not in it: "+path, cy.Do("GET", path, nil, nil), http.StatusNotFound, "not_found")
	}
	want(t, "not in it, adds", cy.Do("POST", trip+"/hikes", body, nil), http.StatusNotFound, "not_found")
	own := w.trip(cy, "Mine", days{})
	want(t, "through another trip", cy.Do("GET", own+strings.TrimPrefix(event, trip)+"/hike", nil, nil), http.StatusNotFound, "not_found")

	want(t, "delete", ana.Do("DELETE", event, nil, nil), http.StatusNoContent)
	want(t, "gone", bo.Do("GET", event+"/hike", nil, nil), http.StatusNotFound, "not_found")
	want(t, "gone, changed", ana.Do("PUT", event+"/hike", planned("x"), nil), http.StatusNotFound, "not_found")
}
