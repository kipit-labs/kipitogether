package main

// Someone on a trip without an account, behind a secret link.

import (
	"net/http"
	"strings"
	"testing"
	"time"

	kipitid "github.com/kipit-labs/kipitid/client"
	"github.com/kipit-labs/kipitid/social/spaces"

	"github.com/kipit-labs/kipitogether/internal/domain"
	"github.com/kipit-labs/kipitogether/internal/usecase/guests"
)

// guest is a browser with no session, opening link.
func (a *testApp) guest(t *testing.T, link string) *client {
	t.Helper()
	token, ok := strings.CutPrefix(link, appURL+"/g#")
	if !ok || len(token) < 40 {
		t.Fatalf("guest link %q", link)
	}
	c := a.client(t)
	c.bearer = token
	return c
}

// invited adds a guest to trip as owner.
func (a *testApp) invited(t *testing.T, owner *client, trip, name string) (string, *client) {
	t.Helper()
	var made struct{ ID, Link string }
	want(t, "invite "+name, owner.do("POST", trip+"/guests", map[string]string{"name": name}, &made), http.StatusCreated)
	return made.ID, a.guest(t, made.Link)
}

func see(t *testing.T, c *client) (guests.View, response) {
	t.Helper()
	var v guests.View
	r := c.do("GET", "/api/guest", nil, &v)
	want(t, "the guest's page", r, http.StatusOK)
	return v, r
}

// A guest sees the plan, votes, answers and ticks off their own to-do, all the members see it, and none of it is left
// once they are taken out.
func TestJourneyGuest(t *testing.T) {
	w := connected(t)
	w.k.Allow(kipitid.CallableApp{ID: "my-hikes", Name: "Hikes", URL: newTrek(t).URL})
	w.friends("Ana", "Bo", "Cy")
	ana, bo, cy := w.from("sub-ana"), w.from("sub-bo"), w.from("sub-cy")
	trip := newTrip(t, ana, map[string]any{"name": "Belledonne", "starts": "2027-06-11", "ends": "2027-06-13", "timeZone": "Europe/Paris"})
	w.join(ana, trip, "bo", spaces.Editor)
	swim := add(t, bo, trip+"/events", map[string]any{"title": "Swim"})
	const ticket = "01JDZ0000000000000000000ZP"
	add(t, ana, trip+"/events", map[string]any{"day": 1, "title": "Train", "starts": "17:10", "note": "Coach 7", "place": "Gare de Lyon", "paper": ticket})
	add(t, ana, trip+"/hikes", map[string]any{"hike": "h1", "day": 2})

	for who, c := range map[string]*client{"an editor": bo} {
		want(t, who, c.do("POST", trip+"/guests", map[string]string{"name": "Sam"}, nil), http.StatusForbidden, "forbidden_role")
	}
	want(t, "a stranger", cy.do("POST", trip+"/guests", map[string]string{"name": "Sam"}, nil), http.StatusNotFound)
	for _, name := range []string{" ", strings.Repeat("x", 41)} {
		want(t, "named "+name, ana.do("POST", trip+"/guests", map[string]string{"name": name}, nil), http.StatusBadRequest, "invalid_guest_name")
	}
	id, sam := w.app.invited(t, ana, trip, " Sam  Roe ")
	if g := read(t, bo, trip).Guests; len(g) != 1 || g[0].ID != id || g[0].Name != "Sam Roe" || g[0].Until != "2027-06-20" || g[0].SeenAt != nil {
		t.Errorf("guests = %+v", g)
	}
	if r := bo.do("GET", trip, nil, nil); strings.Contains(r.String(), sam.bearer) {
		t.Errorf("the secret is told again: %s", r)
	}

	bring := add(t, bo, trip+"/todos", map[string]any{"text": "Bring the kit", "person": id, "due": "2027-06-11"})
	hut := add(t, bo, trip+"/todos", map[string]any{"text": "Book the hut", "person": w.idOf("sub-ana")})
	poll := add(t, bo, trip+"/polls", map[string]any{"question": "Up at 5:00?"})
	over := add(t, bo, trip+"/polls", map[string]any{"question": "Is it on?"})
	want(t, "close", bo.do("POST", trip+"/polls/"+over+"/close", map[string]string{}, nil), http.StatusNoContent)
	want(t, "bo wants it", bo.do("PUT", trip+"/events/"+swim+"/vote", nil, nil), http.StatusNoContent)

	v, r := see(t, sam)
	if v.Name != "Sam Roe" || v.By != "Ana" || v.Until != "2027-06-20" || v.Trip.Name != "Belledonne" || len(v.People) != 3 || !v.People[2].Guest {
		t.Errorf("view = %+v", v)
	}
	if len(v.Events) != 3 || v.Events[0].Votes != 1 || v.Events[0].Mine || v.Events[1].Note != "Coach 7" || v.Events[1].Place != "Gare de Lyon" ||
		v.Events[2].Hike == nil || v.Events[2].Hike.DistanceM != 14200 {
		t.Errorf("events = %+v", v.Events)
	}
	if len(v.Todos) != 1 || v.Todos[0].ID != bring || len(v.Polls) != 1 || v.Polls[0].ID != poll || v.Polls[0].By != "Bo" {
		t.Errorf("todos = %+v, polls = %+v", v.Todos, v.Polls)
	}
	// What is the members' alone: who they are elsewhere, the ticket, where the hike goes, what the others have to do.
	for _, no := range []string{"sub-", w.idOf("sub-ana"), w.idOf("sub-bo"), ticket, "h1", "near", "profile", "walkS", "track", "Book the hut", "Is it on?", "kipitid"} {
		if strings.Contains(r.String(), no) {
			t.Errorf("a guest is told %q: %s", no, r)
		}
	}
	if r.header.Get("Cache-Control") != "no-store" {
		t.Errorf("headers = %v", r.header)
	}

	option := v.Polls[0].Options[0].ID
	which := add(t, bo, trip+"/polls", map[string]any{"question": "Which hut?", "choices": []string{"Merle", "Camp"}})
	if v, _ = see(t, sam); v.Polls[0].ID != which || v.Polls[0].Options[1].Text != "Camp" {
		t.Errorf("choices = %+v", v.Polls)
	}
	want(t, "close it", bo.do("POST", trip+"/polls/"+which+"/close", map[string]string{}, nil), http.StatusNoContent)
	answer := func(a string) response {
		return sam.do("PUT", "/api/guest/polls/"+poll+"/answers", map[string]string{option: a}, nil)
	}
	want(t, "sam wants it", sam.do("PUT", "/api/guest/events/"+swim+"/vote", nil, nil), http.StatusNoContent)
	want(t, "sam says maybe", answer("maybe"), http.StatusBadRequest, "invalid_answer")
	want(t, "sam says no", answer("no"), http.StatusNoContent)
	want(t, "sam says yes", answer("yes"), http.StatusNoContent)
	want(t, "a closed one", sam.do("PUT", "/api/guest/polls/"+over+"/answers", map[string]string{}, nil), http.StatusConflict, "poll_closed")
	want(t, "sam has it", sam.do("PUT", "/api/guest/todos/"+bring+"/done", map[string]bool{"done": true}, nil), http.StatusNoContent)
	want(t, "ana's to-do", sam.do("PUT", "/api/guest/todos/"+hut+"/done", map[string]bool{"done": true}, nil), http.StatusNotFound)
	if v, _ := see(t, sam); !v.Events[0].Mine || v.Events[0].Votes != 2 || v.Polls[0].Options[0].Mine != domain.Yes || v.Polls[0].Options[0].Yes != 1 || !v.Todos[0].Done {
		t.Errorf("after = %+v", v)
	}
	p := read(t, bo, trip)
	if e := p.Events[0]; len(e.Votes) != 2 || e.Votes[1] != id {
		t.Errorf("votes = %v", e.Votes)
	}
	if p.Polls[0].Options[0].Answers[id] != domain.Yes || p.Guests[0].SeenAt == nil || p.Todos[1].Person != id || !p.Todos[1].Done {
		t.Errorf("bo reads %+v", p)
	}
	want(t, "sam changes their mind", sam.do("DELETE", "/api/guest/events/"+swim+"/vote", nil, nil), http.StatusNoContent)
	want(t, "and wants it", sam.do("PUT", "/api/guest/events/"+swim+"/vote", nil, nil), http.StatusNoContent)

	// The secret opens nothing else, and nothing of another trip.
	for _, path := range []string{trip, "/api/trips", trip + "/photos", trip + "/money", trip + "/papers", "/api/auth/me"} {
		if r := sam.do("GET", path, nil, nil); r.status != http.StatusUnauthorized && r.status != http.StatusNotFound {
			t.Errorf("%s as a guest: %d %s", path, r.status, r)
		}
	}
	other := newTrip(t, bo, map[string]any{"name": "Bo's"})
	dive := add(t, bo, other+"/events", map[string]any{"title": "Dive"})
	why := add(t, bo, other+"/polls", map[string]any{"question": "Why?"})
	want(t, "another trip's event", sam.do("PUT", "/api/guest/events/"+dive+"/vote", nil, nil), http.StatusNotFound)
	want(t, "another trip's poll", sam.do("PUT", "/api/guest/polls/"+why+"/answers", map[string]string{}, nil), http.StatusNotFound)
	want(t, "another trip's guest", bo.do("DELETE", other+"/guests/"+id, nil, nil), http.StatusNotFound)
	want(t, "another trip's guest's link", bo.do("POST", other+"/guests/"+id+"/link", nil, nil), http.StatusNotFound)
	want(t, "another trip's guest's to-do", bo.do("POST", other+"/todos", map[string]any{"text": "x", "person": id}, nil), http.StatusBadRequest, "not_member")

	// A to-do goes from a guest to a member, and back.
	give := func(who string, version int) {
		t.Helper()
		want(t, "to "+who, bo.do("PUT", trip+"/todos/"+bring, map[string]any{"text": "Bring the kit", "person": who, "version": version}, nil), http.StatusNoContent)
		if p := read(t, bo, trip); p.Todos[1].Person != who {
			t.Errorf("person = %q, want %q", p.Todos[1].Person, who)
		}
	}
	give(w.idOf("sub-bo"), 1)
	give(id, 2)

	// The trip made again leaves its guests.
	var again struct{ ID string }
	want(t, "again", ana.do("POST", trip+"/again", map[string]any{"name": "Next", "people": true, "todos": true, "ideas": true}, &again), http.StatusCreated)
	if p := read(t, ana, "/api/trips/"+again.ID); len(p.Guests) != 0 || len(p.Todos) != 2 || len(p.Events[0].Votes) != 0 {
		t.Errorf("made again = %+v", p)
	}

	want(t, "bo renews", bo.do("POST", trip+"/guests/"+id+"/link", nil, nil), http.StatusForbidden, "forbidden_role")
	var made struct{ Link string }
	want(t, "ana renews", ana.do("POST", trip+"/guests/"+id+"/link", nil, &made), http.StatusCreated)
	want(t, "the link before", sam.do("GET", "/api/guest", nil, nil), http.StatusNotFound, "guest_link_over")
	sam = w.app.guest(t, made.Link)
	if v, _ := see(t, sam); !v.Events[0].Mine {
		t.Errorf("with a new link = %+v", v.Events[0])
	}
	want(t, "bo removes", bo.do("DELETE", trip+"/guests/"+id, nil, nil), http.StatusForbidden, "forbidden_role")
	want(t, "ana removes", ana.do("DELETE", trip+"/guests/"+id, nil, nil), http.StatusNoContent)
	p = read(t, bo, trip)
	if len(p.Guests) != 0 || len(p.Events[0].Votes) != 1 || len(p.Polls[0].Options[0].Answers) != 0 || len(p.Todos) != 2 || p.Todos[1].Person != "" {
		t.Errorf("without sam = %+v", p)
	}
	for _, route := range []string{"PUT /api/guest/events/" + swim + "/vote", "PUT /api/guest/todos/" + bring + "/done", "PUT /api/guest/polls/" + poll + "/answers", "GET /api/guest"} {
		method, path := split(route)
		want(t, route+" once out", sam.do(method, path, "{}", nil), http.StatusNotFound, "guest_link_over")
	}
	sam.bearer = ""
	want(t, "no secret", sam.do("GET", "/api/guest", nil, nil), http.StatusNotFound, "guest_link_over")
}

// A link works until a week after the trip, wherever its dates go; a month without dates; and not once nobody is left to
// take the guest out.
func TestJourneyGuestLinkEnds(t *testing.T) {
	w := connected(t)
	ana := w.friends("Ana", "Bo")[0]
	trip := newTrip(t, ana, map[string]any{"name": "Belledonne", "starts": "2027-06-11", "ends": "2027-06-13", "timeZone": "Europe/Paris"})
	at := func(s string) {
		t.Helper()
		when, err := time.Parse(time.RFC3339, s)
		if err != nil {
			t.Fatal(err)
		}
		w.app.clock.set(when)
	}
	at("2027-06-01T12:00:00Z")
	id, sam := w.app.invited(t, ana, trip, "Sam")
	at("2027-06-20T21:59:00Z") // 23:59 in Paris
	see(t, sam)
	at("2027-06-20T22:00:00Z")
	want(t, "the day after", sam.do("GET", "/api/guest", nil, nil), http.StatusNotFound, "guest_link_over")
	want(t, "voting then", sam.do("PUT", "/api/guest/events/x/vote", nil, nil), http.StatusNotFound, "guest_link_over")
	want(t, "a new guest then", ana.do("POST", trip+"/guests", map[string]string{"name": "Kim"}, nil), http.StatusBadRequest, "guest_trip_over")
	want(t, "a new link then", ana.do("POST", trip+"/guests/"+id+"/link", nil, nil), http.StatusBadRequest, "guest_trip_over")
	want(t, "the trip a week later", ana.do("PATCH", trip, map[string]string{"starts": "2027-06-18", "ends": "2027-06-20"}, nil), http.StatusNoContent)
	if v, _ := see(t, sam); v.Until != "2027-06-27" {
		t.Errorf("until %s", v.Until)
	}

	someday := newTrip(t, ana, map[string]any{"name": "Someday"})
	_, kim := w.app.invited(t, ana, someday, "Kim")
	if v, _ := see(t, kim); v.Until != "2027-07-20" {
		t.Errorf("without dates, until %s", v.Until)
	}
	at("2027-07-21T00:00:00Z")
	want(t, "a month later", kim.do("GET", "/api/guest", nil, nil), http.StatusNotFound, "guest_link_over")

	at("2027-06-21T12:00:00Z")
	want(t, "the trip is deleted", ana.do("DELETE", someday, nil, nil), http.StatusNoContent)
	want(t, "a trip no more", kim.do("GET", "/api/guest", nil, nil), http.StatusNotFound, "guest_link_over")
	w.k.DeleteUser("sub-ana")
	w.pull()
	want(t, "nobody left", sam.do("GET", "/api/guest", nil, nil), http.StatusNotFound, "guest_link_over")
}
