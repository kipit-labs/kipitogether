package main

// A hike planned in kipitrek, put in a trip's plan: a server here answers as its /api/world/v1 does.

import (
	"io"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"

	kipitid "github.com/kipit-labs/kipitid/client"
	"github.com/kipit-labs/kipitid/social/spaces"

	"github.com/kipit-labs/kipitogether/internal/domain"
)

// fakeTrek is kipitrek, with a planned hike of that name, or answering status.
type fakeTrek struct {
	*httptest.Server
	name   string
	status int
	asked  []string
	pass   pass
}

const hikeFacts = `"distanceM":14200,"elevationGainM":1050,"elevationLossM":1050,"maxEleM":2086.4,"walkS":22500,"near":[5.51,44.81],"profile":[[0,1100],[7100,2086],[14200,1100]]`

func newTrek(t *testing.T) *fakeTrek {
	f := &fakeTrek{name: "Grand Veymont & back"}
	f.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api/world/v1/app" {
			_, _ = io.WriteString(w, `{"app":"kipitrek"}`)
			return
		}
		f.asked, f.pass = append(f.asked, r.Method+" "+r.URL.RequestURI()), passOf(r)
		hike := `{"id":"h1","name":"` + f.name + `",` + hikeFacts
		switch {
		case f.status != 0:
			w.WriteHeader(f.status)
		case r.URL.Path == "/api/world/v1/hikes":
			_, _ = io.WriteString(w, `[`+hike+`}]`)
		case r.URL.Path == "/api/world/v1/hikes/h1":
			_, _ = io.WriteString(w, hike+`,"track":[[[5.5,44.8,1100],[5.51,44.81,2086.4]],[[5.52,44.82],[5.5,44.8]]]}`)
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	t.Cleanup(f.Close)
	return f
}

// hikesIn are the events of a trip that are hikes, as c reads them.
func hikesIn(t *testing.T, c *client, trip string) []domain.Event {
	t.Helper()
	var p domain.Plan
	want(t, "plan", c.do("GET", trip, nil, &p), http.StatusOK)
	return slices.DeleteFunc(p.Events, func(e domain.Event) bool { return e.Hike == nil })
}

func TestJourneyHikes(t *testing.T) {
	w, trek := connected(t), newTrek(t)
	w.k.Allow(kipitid.CallableApp{ID: "my-hikes", Name: "Hikes", URL: trek.URL})
	w.friends("Ana", "Bo", "Cy")
	ana, bo, cy := w.from("sub-ana"), w.from("sub-bo"), w.from("sub-cy")
	trip := newTrip(t, ana, map[string]any{"name": "Vercors", "starts": "2027-06-11", "ends": "2027-06-13"})
	w.join(ana, trip, "bo", spaces.Viewer)

	var list *domain.PlannedHikes
	want(t, "planned", ana.do("GET", trip+"/hikes", nil, &list), http.StatusOK)
	if list == nil || list.URL != trek.URL+"/plan" || len(list.Hikes) != 1 || list.Hikes[0].URL != trek.URL+"/hikes/h1" || list.Hikes[0].WalkS != 22500 {
		t.Fatalf("planned %+v", list)
	}
	if trek.pass != (pass{Aud: "my-hikes", Sub: "sub-ana"}) {
		t.Errorf("asked with %+v", trek.pass)
	}

	add := map[string]any{"hike": "h1", "day": 2, "starts": "09:00", "ends": "15:15"}
	var made struct{ ID string }
	want(t, "add", ana.do("POST", trip+"/hikes", add, &made), http.StatusCreated)
	trek.asked = nil
	got := hikesIn(t, bo, trip)
	if len(got) != 1 || got[0].ID != made.ID || got[0].Title != trek.name || got[0].Day != 2 || got[0].Starts != "09:00" || got[0].Ends != "15:15" {
		t.Fatalf("bo sees %+v", got)
	}
	if h := got[0].Hike; h.ID != "h1" || h.Owner == "" || h.DistanceM != 14200 || *h.MaxEleM != 2086.4 || len(h.Profile) != 3 || h.Near != [2]float64{5.51, 44.81} || h.Track != nil {
		t.Errorf("bo's hike %+v", h)
	}

	// Bo has the route without anyone asking kipitrek, and Ana's changes once she looks at it.
	event := trip + "/events/" + made.ID
	trek.name = "Grand Veymont"
	var h domain.Hike
	want(t, "bo's route", bo.do("GET", event+"/hike", nil, &h), http.StatusOK)
	if h.Name != "Grand Veymont & back" || len(h.Track) != 2 || len(h.Track[1][0]) != 2 || len(trek.asked) != 0 {
		t.Errorf("bo's route %+v, asked %v", h, trek.asked)
	}
	for _, name := range []string{"Grand Veymont", "Grand Veymont"} { // the second time, nothing changed
		h = domain.Hike{}
		want(t, "ana's route", ana.do("GET", event+"/hike", nil, &h), http.StatusOK)
		if h.Name != name || h.Owner == "" || len(h.Track) != 2 {
			t.Errorf("ana's route %+v", h)
		}
	}
	h = domain.Hike{}
	want(t, "bo's after", bo.do("GET", event+"/hike", nil, &h), http.StatusOK)
	if h.Name != "Grand Veymont" {
		t.Errorf("bo's after %q", h.Name)
	}
	for _, status := range []int{http.StatusNotFound, http.StatusBadGateway} { // walked or deleted there, then away
		trek.status = status
		want(t, "kept", ana.do("GET", event+"/hike", nil, &h), http.StatusOK)
		if h.Name != "Grand Veymont" || len(h.Track) != 2 {
			t.Errorf("after a %d: %+v", status, h)
		}
	}

	file := bo.do("GET", event+"/hike.gpx", nil, nil)
	want(t, "file", file, http.StatusOK)
	if at := file.header.Get("Content-Disposition"); at != `attachment; filename="Grand Veymont.gpx"` {
		t.Errorf("named %s", at)
	}
	if s := string(file.body); strings.Count(s, "<trkseg>") != 2 || !strings.Contains(s, `<trkpt lat="44.81" lon="5.51"><ele>2086.4</ele></trkpt>`) || !strings.Contains(s, "<name>Grand Veymont</name>") {
		t.Errorf("file %s", s)
	}

	// Editing the event keeps its hike, and nobody brings one in that way.
	edit := map[string]any{"title": "Up we go", "day": 3, "version": 1, "hike": map[string]any{"id": "x", "name": "Fake"}}
	want(t, "edit", ana.do("PUT", event, edit, nil), http.StatusNoContent)
	want(t, "a fake one", ana.do("POST", trip+"/events", map[string]any{"title": "No", "day": 1, "hike": map[string]any{"id": "x"}}, nil), http.StatusCreated)
	if got := hikesIn(t, bo, trip); len(got) != 1 || got[0].Title != "Up we go" || got[0].Hike.Name != "Grand Veymont" {
		t.Errorf("edited %+v", got)
	}

	want(t, "a viewer adds", bo.do("POST", trip+"/hikes", add, nil), http.StatusForbidden, "forbidden_role")
	want(t, "a viewer picks", bo.do("GET", trip+"/hikes", nil, nil), http.StatusForbidden, "forbidden_role")
	for _, path := range []string{trip + "/hikes", event + "/hike", event + "/hike.gpx"} {
		want(t, "not in it: "+path, cy.do("GET", path, nil, nil), http.StatusNotFound, "not_found")
	}
	want(t, "not in it, adds", cy.do("POST", trip+"/hikes", add, nil), http.StatusNotFound, "not_found")
	own := newTrip(t, cy, map[string]any{"name": "Mine"})
	want(t, "through another trip", cy.do("GET", own+"/events/"+made.ID+"/hike", nil, nil), http.StatusNotFound, "not_found")

	want(t, "delete", ana.do("DELETE", event, nil, nil), http.StatusNoContent)
	want(t, "gone", bo.do("GET", event+"/hike", nil, nil), http.StatusNotFound, "not_found")
}

func TestJourneyHikesRefused(t *testing.T) {
	w, trek := connected(t), newTrek(t)
	w.k.Allow(kipitid.CallableApp{ID: "my-hikes", Name: "Hikes", URL: trek.URL})
	w.friends("Ana")
	ana := w.from("sub-ana")
	trip := newTrip(t, ana, map[string]any{"name": "Vercors"})
	add := map[string]any{"hike": "h1", "day": 1}
	want(t, "no such hike", ana.do("POST", trip+"/hikes", map[string]any{"hike": "../app", "day": 1}, nil), http.StatusNotFound, "not_found")
	want(t, "a wrong day", ana.do("POST", trip+"/hikes", map[string]any{"hike": "h1", "day": -1}, nil), http.StatusBadRequest, "invalid_day")
	trek.status = http.StatusBadGateway
	want(t, "away", ana.do("GET", trip+"/hikes", nil, nil), http.StatusServiceUnavailable, "app_away")
	want(t, "away, adds", ana.do("POST", trip+"/hikes", add, nil), http.StatusServiceUnavailable, "app_away")
	if got := hikesIn(t, ana, trip); len(got) != 0 {
		t.Errorf("added all the same: %+v", got)
	}
}

func TestJourneyHikesWithoutKipitrek(t *testing.T) {
	w := connected(t)
	w.friends("Ana")
	there, alone := w.from("sub-ana"), newTestApp(t).setUp(t)
	for name, c := range map[string]*client{"none allowed": there, "not connected": alone} {
		trip := newTrip(t, c, map[string]any{"name": "Vercors"})
		list := &domain.PlannedHikes{}
		want(t, name, c.do("GET", trip+"/hikes", nil, &list), http.StatusOK)
		if list != nil {
			t.Errorf("%s: %+v", name, list)
		}
		want(t, name+", adds", c.do("POST", trip+"/hikes", map[string]any{"hike": "h1", "day": 1}, nil), http.StatusNotFound, "not_found")
	}
}
