package main

import (
	"net/http"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/kipit-labs/kipitid/social/spaces"
)

// The others of a trip are told, by kipitid, of a poll to answer, until it is closed or deleted; a nudge tells those who
// haven't answered again.
func TestJourneyNotices(t *testing.T) {
	w := connected(t)
	w.friends("Ana", "Bo", "Cy")
	ana, bo := w.from("sub-ana"), w.from("sub-bo")
	trip := newTrip(t, ana, map[string]any{"name": "Vercors"})
	w.join(ana, trip, "bo", spaces.Editor)
	w.join(ana, trip, "cy", spaces.Viewer)
	space := w.k.Spaces()[0].ID
	notified(t, bo, "bo")
	notified(t, w.from("sub-cy"), "cy")
	w.k.SetRings("sub-bo") // kipitid's screens ring Bo: this app rings the others only
	hut := add(t, ana, trip+"/polls", map[string]any{"question": "Which hut?"})
	if rung := w.app.rung(); len(rung) != 1 || rung["cy"].Title != "Ana asks" {
		t.Errorf("rung here: %+v", rung)
	}
	early := add(t, bo, trip+"/polls", map[string]any{"question": "Up at 5?"})
	w.told("asked", "poll by sub-ana, Which hut?", "poll by sub-bo, Up at 5?")
	if n := w.k.Notices()[0]; n.Thing != hut || n.SpaceID != space || !slices.Equal(n.To, []string{"sub-bo", "sub-cy"}) {
		t.Errorf("told %+v", n)
	}
	var p struct {
		Polls []struct {
			ID      string
			Options []struct{ ID string }
		}
	}
	want(t, "the trip", bo.do("GET", trip, nil, &p), http.StatusOK)
	option := p.Polls[slices.IndexFunc(p.Polls, func(o struct {
		ID      string
		Options []struct{ ID string }
	}) bool {
		return o.ID == hut
	})].Options[0].ID
	want(t, "bo answers", bo.do("PUT", trip+"/polls/"+hut+"/answers", map[string]string{option: "yes"}, nil), http.StatusNoContent)
	want(t, "bo nudges", bo.do("POST", trip+"/polls/"+hut+"/nudge", nil, nil), http.StatusNoContent)
	w.told("nudged", "poll by sub-bo, Up at 5?", "poll by sub-bo, Which hut?")
	if n := w.k.Notices()[1]; !slices.Equal(n.To, []string{"sub-ana", "sub-cy"}) {
		t.Errorf("nudged %+v", n)
	}
	want(t, "close", ana.do("POST", trip+"/polls/"+hut+"/close", map[string]string{}, nil), http.StatusNoContent)
	w.told("closed", "poll by sub-bo, Up at 5?")
	want(t, "delete", bo.do("DELETE", trip+"/polls/"+early, nil, nil), http.StatusNoContent)
	w.told("deleted")
}

// told waits for kipitid to have been told of want and no more, each as "type by who, name".
func (w *world) told(what string, want ...string) {
	w.t.Helper()
	var got []string
	for range 300 {
		got = nil
		for _, n := range w.k.Notices() {
			got = append(got, strings.TrimSuffix(n.Type+" by "+n.From+", "+n.Name, ", "))
		}
		slices.Sort(got)
		if slices.Equal(got, want) {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	w.t.Fatalf("%s: told %q, want %q", what, got, want)
}
