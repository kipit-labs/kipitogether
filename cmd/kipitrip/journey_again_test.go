package main

// A new trip filled from one that is over.

import (
	"net/http"
	"testing"
)

func TestJourneyAgain(t *testing.T) {
	w := newTestApp(t)
	c := w.friends("ana", "bo", "cy")
	ana, bo, cy := c[0], c[1], c[2]
	trip := w.trip(ana, "Belledonne", days{"2027-06-11", "2027-06-13", ""}, "bo:viewer", "cy")
	add(t, ana, trip+"/events", map[string]any{"day": 2, "title": "Lake", "starts": "09:00", "ends": "17:00", "note": "Boots", "place": "Lac du Merle", "paper": "01JDZ0000000000000000000ZV"})
	add(t, ana, trip+"/events", map[string]any{"day": 2, "title": "Breakfast", "starts": "08:00"})
	add(t, ana, trip+"/events", map[string]any{"day": 0, "title": "Swim"})
	todo := add(t, ana, trip+"/todos", map[string]any{"text": "Book the hut", "person": "bo", "due": "2027-05-01"})
	want(t, "done", ana.Do("PUT", trip+"/todos/"+todo+"/done", map[string]any{"done": true}, nil), http.StatusNoContent)

	tent := add(t, ana, trip+"/packing", map[string]any{"text": "Tent", "shared": true})
	want(t, "ana brings it", ana.Do("PUT", trip+"/packing/"+tent+"/mine", map[string]any{"mine": true}, nil), http.StatusNoContent)
	want(t, "packed", ana.Do("PUT", trip+"/packing/"+tent+"/packed", map[string]any{"packed": true}, nil), http.StatusNoContent)
	add(t, ana, trip+"/packing", map[string]any{"text": "Head torch"})

	all := map[string]any{"from": idOf(trip), "packing": true, "todos": true, "ideas": true, "plan": true}
	next := w.trip(ana, "Vercors", days{}, "bo:viewer")
	want(t, "again", ana.Do("POST", next+"/again", all, nil), http.StatusNoContent)
	p := read(t, ana, next)
	if titles(p, 2) != "Breakfast, Lake" || titles(p, 0) != "Swim" {
		t.Errorf("events %+v", p.Events)
	}
	for _, e := range p.Events {
		if e.Paper != "" || e.Title == "Lake" && (e.Starts != "09:00" || e.Ends != "17:00" || e.Note != "Boots" || e.Place != "Lac du Merle") {
			t.Errorf("event %+v", e)
		}
	}
	if len(p.Todos) != 1 || p.Todos[0].Done || p.Todos[0].Due != "" || p.Todos[0].Person != "bo" {
		t.Errorf("to-dos %+v", p.Todos)
	}
	if len(p.Packing) != 2 || p.Packing[0].Text != "Tent" || !p.Packing[0].Shared || p.Packing[0].Person != "" || len(p.Packing[0].Packed) != 0 || p.Packing[1].Shared {
		t.Errorf("packing %+v", p.Packing)
	}
	if old := read(t, ana, trip); len(old.Events) != 3 || !old.Todos[0].Done {
		t.Errorf("the first one changed: %+v", old)
	}
	want(t, "twice", ana.Do("POST", next+"/again", all, nil), http.StatusConflict, "trip_not_new")
	want(t, "by a viewer there", bo.Do("POST", next+"/again", all, nil), http.StatusForbidden, "forbidden_role")

	// Who only sees a trip makes their own of it; a to-do of someone who isn't in it is nobody's.
	own := w.trip(bo, "Mine", days{})
	want(t, "by a viewer", bo.Do("POST", own+"/again", map[string]any{"from": idOf(next), "todos": true}, nil), http.StatusNoContent)
	if p = read(t, bo, own); len(p.Events)+len(p.Packing) != 0 || len(p.Todos) != 1 || p.Todos[0].Person != "bo" {
		t.Errorf("bo's %+v", p)
	}
	alone := w.trip(ana, "Alone", days{})
	want(t, "alone", ana.Do("POST", alone+"/again", map[string]any{"from": idOf(trip), "todos": true}, nil), http.StatusNoContent)
	if p = read(t, ana, alone); p.Todos[0].Person != "" {
		t.Errorf("alone %+v", p)
	}
	theirs := w.trip(cy, "Cy's", days{})
	want(t, "from one they aren't in", cy.Do("POST", theirs+"/again", map[string]any{"from": idOf(own)}, nil), http.StatusNotFound, "not_found")
}
