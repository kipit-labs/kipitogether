package main

// Another trip made from one that is over.

import (
	"net/http"
	"slices"
	"testing"

	"github.com/kipit-labs/kipitid/social/spaces"
)

type madeJSON struct {
	ID      string
	Without []string
}

func TestJourneyAgain(t *testing.T) {
	w := connected(t)
	c := w.friends("Ana", "Bo", "Cy") // both Ana's friends, not each other's
	ana, bo, cy := c[0], c[1], c[2]
	trip := newTrip(t, ana, map[string]any{"name": "Belledonne", "starts": "2027-06-11", "ends": "2027-06-13"})
	w.join(ana, trip, "bo", spaces.Viewer)
	w.join(ana, trip, "cy", spaces.Editor)
	add(t, ana, trip+"/events", map[string]any{"day": 2, "title": "Lake", "starts": "09:00", "ends": "17:00", "note": "Boots", "place": "Lac du Merle", "paper": "01JDZ0000000000000000000ZV"})
	add(t, ana, trip+"/events", map[string]any{"day": 2, "title": "Breakfast", "starts": "08:00"})
	add(t, ana, trip+"/events", map[string]any{"day": 0, "title": "Swim"})
	todo := add(t, ana, trip+"/todos", map[string]any{"text": "Book the hut", "person": w.idOf("sub-bo"), "due": "2027-05-01"})
	want(t, "done", ana.do("PUT", trip+"/todos/"+todo+"/done", map[string]any{"done": true}, nil), http.StatusNoContent)

	tent := add(t, ana, trip+"/packing", map[string]any{"text": "Tent", "shared": true})
	want(t, "ana brings it", ana.do("PUT", trip+"/packing/"+tent+"/mine", map[string]any{"mine": true}, nil), http.StatusNoContent)
	want(t, "packed", ana.do("PUT", trip+"/packing/"+tent+"/packed", map[string]any{"packed": true}, nil), http.StatusNoContent)
	add(t, ana, trip+"/packing", map[string]any{"text": "Head torch"})

	var made madeJSON
	all := map[string]any{"packing": true, "name": "Vercors", "timeZone": "Europe/Paris", "people": true, "todos": true, "ideas": true, "plan": true}
	want(t, "again", ana.do("POST", trip+"/again", all, &made), http.StatusCreated)
	p := read(t, ana, "/api/trips/"+made.ID)
	if p.Name != "Vercors" || p.Starts != "" || p.TimeZone != "Europe/Paris" || p.Role != spaces.Owner || len(made.Without) != 0 || len(p.Members) != 3 {
		t.Fatalf("made %+v: %+v", made, p)
	}
	if titles(p, 2) != "Breakfast, Lake" || titles(p, 0) != "Swim" {
		t.Errorf("events %+v", p.Events)
	}
	for _, e := range p.Events {
		if e.Paper != "" || e.Title == "Lake" && (e.Starts != "09:00" || e.Ends != "17:00" || e.Note != "Boots" || e.Place != "Lac du Merle") {
			t.Errorf("event %+v", e)
		}
	}
	if len(p.Todos) != 1 || p.Todos[0].Done || p.Todos[0].Due != "" || p.Todos[0].Person != w.idOf("sub-bo") {
		t.Errorf("to-dos %+v", p.Todos)
	}
	if len(p.Packing) != 2 || p.Packing[0].Text != "Tent" || !p.Packing[0].Shared || p.Packing[0].Person != "" || len(p.Packing[0].Packed) != 0 || p.Packing[1].Shared {
		t.Errorf("packing %+v", p.Packing)
	}
	if old := read(t, ana, trip); len(old.Events) != 3 || !old.Todos[0].Done {
		t.Errorf("the first one changed: %+v", old)
	}

	// Who only sees a trip makes their own of it, with their own friends: its owner can edit there, no more.
	want(t, "by a viewer", bo.do("POST", trip+"/again", map[string]any{"name": "Mine", "people": true, "todos": true}, &made), http.StatusCreated)
	p = read(t, bo, "/api/trips/"+made.ID)
	if !slices.Equal(made.Without, []string{"Cy"}) || len(p.Members) != 2 || p.Role != spaces.Owner || len(p.Events) != 0 || len(p.Packing) != 0 {
		t.Errorf("made %+v: %+v", made, p)
	}
	if got := read(t, ana, "/api/trips/"+made.ID); got.Role != spaces.Editor {
		t.Errorf("ana is %s there", got.Role)
	}
	want(t, "cy isn't in it", cy.do("GET", "/api/trips/"+made.ID, nil, nil), http.StatusNotFound)

	// Alone: a to-do of someone else is nobody's.
	want(t, "alone", ana.do("POST", trip+"/again", map[string]any{"name": "Alone", "todos": true}, &made), http.StatusCreated)
	if p = read(t, ana, "/api/trips/"+made.ID); len(p.Members) != 1 || p.Todos[0].Person != "" {
		t.Errorf("alone %+v", p)
	}
	want(t, "no name", ana.do("POST", trip+"/again", map[string]any{"name": " "}, nil), http.StatusBadRequest, "invalid_space_name")
	di := w.signIn("sub-di", "Di")
	want(t, "not in it", di.do("POST", trip+"/again", all, nil), http.StatusNotFound, "not_found")
}
