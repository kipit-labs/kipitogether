package main

import (
	"fmt"
	"net/http"
	"slices"
	"strings"
	"testing"

	"github.com/kipit-labs/kipitid/social/spaces"

	"github.com/kipit-labs/kipitrip/internal/domain"
	"github.com/kipit-labs/kipitrip/internal/usecase/guests"
)

func TestJourneyPacking(t *testing.T) {
	w := connected(t)
	c := w.friends("Ana", "Bo", "Cy", "Di")
	ana, bo, cy, di := c[0], c[1], c[2], c[3]
	trip := newTrip(t, ana, map[string]any{"name": "Belledonne"})
	w.join(ana, trip, "bo", spaces.Editor)
	w.join(ana, trip, "cy", spaces.Viewer)
	idBo, idCy := w.idOf("sub-bo"), w.idOf("sub-cy")
	sam, guest := w.app.invited(t, ana, trip, "Sam")

	tent := add(t, bo, trip+"/packing", map[string]any{"text": " Tent ", "shared": true})
	torch := add(t, bo, trip+"/packing", map[string]any{"text": "Head torch"})
	put := func(c *client, id, what string, v any) response {
		return c.do("PUT", trip+"/packing/"+id+"/"+what, map[string]any{what: v}, nil)
	}
	ok := func(what string, r response) {
		t.Helper()
		want(t, what, r, http.StatusNoContent)
	}
	is := func(id, person string, packed ...string) {
		t.Helper()
		p := read(t, ana, trip)
		i := slices.IndexFunc(p.Packing, func(t domain.Thing) bool { return t.ID == id })
		slices.Sort(packed)
		if got := p.Packing[i]; got.Person != person || !slices.Equal(slices.Sorted(slices.Values(got.Packed)), packed) {
			t.Fatalf("%s = %+v, want %q with it in the bags of %v", got.Text, got, person, packed)
		}
	}
	if p := read(t, cy, trip).Packing; len(p) != 2 || p[0].Text != "Tent" || !p[0].Shared || p[1].Shared {
		t.Fatalf("packing = %+v", p)
	}

	// An editor writes the list; a viewer only says what they bring.
	want(t, "a viewer adds", cy.do("POST", trip+"/packing", map[string]any{"text": "x"}, nil), http.StatusForbidden, "forbidden_role")
	want(t, "a viewer deletes", cy.do("DELETE", trip+"/packing/"+tent, nil, nil), http.StatusForbidden, "forbidden_role")
	want(t, "a viewer gives", put(cy, tent, "person", idBo), http.StatusForbidden, "forbidden_role")
	want(t, "no text", bo.do("POST", trip+"/packing", map[string]any{"text": " "}, nil), http.StatusBadRequest)
	want(t, "too long", bo.do("POST", trip+"/packing", map[string]any{"text": strings.Repeat("x", 1000)}, nil), http.StatusBadRequest)
	for what, r := range map[string]response{
		"adds": di.do("POST", trip+"/packing", map[string]any{"text": "x"}, nil), "deletes": di.do("DELETE", trip+"/packing/"+tent, nil, nil),
		"gives": put(di, tent, "person", ""), "brings": put(di, tent, "mine", true), "packs": put(di, torch, "packed", true),
	} {
		want(t, "a stranger "+what, r, http.StatusNotFound, "not_found")
	}

	want(t, "nobody brings it", put(bo, tent, "packed", true), http.StatusBadRequest, "thing_nobody")
	ok("cy brings it", put(cy, tent, "mine", true))
	ok("cy still does", put(cy, tent, "mine", true))
	want(t, "bo takes it too", put(bo, tent, "mine", true), http.StatusConflict, "thing_taken")
	ok("bo brings no tent", put(bo, tent, "mine", false))
	ok("cy packs it", put(cy, tent, "packed", true))
	ok("and again", put(cy, tent, "packed", true))
	is(tent, idCy, idCy)
	ok("bo unpacks it for cy", put(bo, tent, "packed", false))
	is(tent, idCy)
	ok("and packs it", put(bo, tent, "packed", true))
	ok("bo brings it instead", put(bo, tent, "person", idBo)) // in nobody's bag then
	is(tent, idBo)
	want(t, "cy packs bo's", put(cy, tent, "packed", true), http.StatusForbidden, "forbidden_role")
	want(t, "someone not there", put(bo, tent, "person", w.idOf("sub-di")), http.StatusBadRequest, "not_member")

	// What everyone brings is in each one's own bag.
	want(t, "one for all", put(bo, torch, "mine", true), http.StatusBadRequest, "thing_not_shared")
	want(t, "given to one", put(bo, torch, "person", idBo), http.StatusBadRequest, "thing_not_shared")
	ok("cy's torch", put(cy, torch, "packed", true))
	ok("bo's torch", put(bo, torch, "packed", true))
	is(torch, "", idBo, idCy)

	// A guest does as a viewer, and is told names, never ids.
	as := func(id, what string, v bool) response {
		return guest.do("PUT", "/api/guest/packing/"+id+"/"+what, map[string]any{what: v}, nil)
	}
	want(t, "the guest takes bo's", as(tent, "mine", true), http.StatusConflict, "thing_taken")
	want(t, "the guest packs bo's", as(tent, "packed", true), http.StatusNotFound, "not_found")
	ok("the guest's torch", as(torch, "packed", true))
	v, r := see(t, guest)
	if !slices.Equal(v.Packing, []guests.Thing{{ID: tent, Text: "Tent", Shared: true, By: "Bo"}, {ID: torch, Text: "Head torch", Packed: true, Count: 3}}) {
		t.Errorf("a guest sees %+v", v.Packing)
	}
	if strings.Contains(r.String(), idBo) {
		t.Errorf("a guest is told who bo is: %s", r)
	}
	ok("bo gives it back", put(bo, tent, "mine", false))
	ok("the guest brings it", as(tent, "mine", true))
	ok("and packs it", as(tent, "packed", true))
	is(tent, sam, sam)
	if v, _ = see(t, guest); !v.Packing[0].Mine || !v.Packing[0].Packed || v.Packing[0].By != "Sam" {
		t.Errorf("the guest brings %+v", v.Packing[0])
	}
	want(t, "cy takes the guest's", put(cy, tent, "mine", true), http.StatusConflict, "thing_taken")

	// Nothing of another trip is reached through this one.
	other := newTrip(t, ana, map[string]any{"name": "Vercors"})
	theirs := add(t, ana, other+"/packing", map[string]any{"text": "Rope", "shared": true})
	for what, r := range map[string]response{
		"gives": put(bo, theirs, "person", idBo), "brings": put(bo, theirs, "mine", true), "packs": put(bo, theirs, "packed", true),
		"deletes": bo.do("DELETE", trip+"/packing/"+theirs, nil, nil), "brings as a guest": as(theirs, "mine", true), "packs as a guest": as(theirs, "packed", true),
	} {
		want(t, what+" another trip's", r, http.StatusNotFound, "not_found")
	}

	// Who leaves, member or guest, brings nothing anymore, and another may.
	want(t, "the guest is out", ana.do("DELETE", trip+"/guests/"+sam, nil, nil), http.StatusNoContent)
	is(tent, "")
	ok("cy brings it", put(cy, tent, "mine", true))
	want(t, "cy is out", ana.do("DELETE", trip+"/members/"+idCy, nil, nil), http.StatusNoContent)
	is(tent, "")
	is(torch, "", idBo)
	ok("bo brings it", put(bo, tent, "mine", true))
	is(tent, idBo)

	ok("deleted", bo.do("DELETE", trip+"/packing/"+torch, nil, nil))
	want(t, "deleted twice", bo.do("DELETE", trip+"/packing/"+torch, nil, nil), http.StatusNotFound)
	for i := range 499 {
		add(t, bo, trip+"/packing", map[string]any{"text": fmt.Sprint("thing ", i)})
	}
	want(t, "too many", bo.do("POST", trip+"/packing", map[string]any{"text": "x"}, nil), http.StatusBadRequest, "trip_full")
}
