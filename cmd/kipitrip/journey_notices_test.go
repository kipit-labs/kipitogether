package main

import (
	"net/http"
	"slices"
	"testing"

	"github.com/kipit-labs/kipitid/social/spaces"
)

// The others of a trip are told, by kipitid, of a poll to answer, until it is closed or deleted; a nudge tells those who
// haven't answered again.
func TestJourneyNotices(t *testing.T) {
	w := newTestApp(t)
	c := w.friends("ana", "bo", "cy")
	ana, bo := c[0], c[1]
	trip := w.trip(ana, "Vercors", days{})
	w.in(ana, trip, "bo", spaces.Editor)
	w.in(ana, trip, "cy", spaces.Viewer)
	hut := add(t, ana, trip+"/polls", map[string]any{"question": "Which hut?"})
	early := add(t, bo, trip+"/polls", map[string]any{"question": "Up at 5?"})
	w.Told("asked", "poll by ana, Which hut?", "poll by bo, Up at 5?")
	if n := w.Notices()[0]; n.Thing != hut || n.SpaceID != idOf(trip) || !slices.Equal(n.To, []string{"bo", "cy"}) {
		t.Errorf("told %+v", n)
	}
	var p struct {
		Polls []struct {
			ID      string
			Options []struct{ ID string }
		}
	}
	want(t, "the trip", bo.Do("GET", trip, nil, &p), http.StatusOK)
	option := p.Polls[slices.IndexFunc(p.Polls, func(o struct {
		ID      string
		Options []struct{ ID string }
	}) bool {
		return o.ID == hut
	})].Options[0].ID
	want(t, "bo answers", bo.Do("PUT", trip+"/polls/"+hut+"/answers", map[string]string{option: "yes"}, nil), http.StatusNoContent)
	w.clock.set(t, "2099-01-01T12:00:00Z")
	want(t, "bo nudges", bo.Do("POST", trip+"/polls/"+hut+"/nudge", nil, nil), http.StatusNoContent)
	w.Told("nudged", "poll by ana, Which hut?", "poll by bo, Up at 5?", "poll by bo, Which hut?")
	if n := w.Notices()[2]; !slices.Equal(n.To, []string{"ana", "cy"}) {
		t.Errorf("nudged %+v", n)
	}
	want(t, "close", ana.Do("POST", trip+"/polls/"+hut+"/close", map[string]string{}, nil), http.StatusNoContent)
	w.Told("closed", "poll by bo, Up at 5?")
	want(t, "delete", bo.Do("DELETE", trip+"/polls/"+early, nil, nil), http.StatusNoContent)
	w.Told("deleted")
}
