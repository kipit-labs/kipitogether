package main

// Someone on a trip without an account, behind a secret link.

import (
	"net/http"
	"strings"
	"testing"

	"github.com/kipit-labs/kipitid/client/backend/backendtest"
	"github.com/kipit-labs/kipitid/social/spaces"

	"github.com/kipit-labs/kipitrip/internal/domain"
	"github.com/kipit-labs/kipitrip/internal/usecase/guests"
)

// guest is a browser of someone without an account, by the secret of their link.
func (a *testApp) guest(t *testing.T, token string) *client {
	t.Helper()
	if len(token) < 40 {
		t.Fatalf("a guest's secret is %q", token)
	}
	return &client{a.With(token), token}
}

// invited adds a guest to trip as owner.
func (a *testApp) invited(t *testing.T, owner *client, trip, name string) (string, *client) {
	t.Helper()
	var made guests.Made
	want(t, "invite "+name, owner.Do("POST", trip+"/guests", map[string]string{"name": name}, &made), http.StatusCreated)
	return made.ID, a.guest(t, made.Token)
}

func see(t *testing.T, c *client) (guests.View, backendtest.Response) {
	t.Helper()
	var v guests.View
	r := c.Do("GET", "/api/public/guest", nil, &v)
	want(t, "the guest's page", r, http.StatusOK)
	return v, r
}

// A guest sees the plan, votes, answers and ticks off their own to-do, all the members see it, and none of it is left
// once they are taken out.
func TestJourneyGuest(t *testing.T) {
	w := newTestApp(t)
	c := w.friends("ana", "bo", "cy")
	ana, bo, cy := c[0], c[1], c[2]
	trip := w.trip(ana, "Belledonne", days{"2027-06-11", "2027-06-13", "Europe/Paris"})
	w.in(ana, trip, "bo", spaces.Editor)
	swim := add(t, bo, trip+"/events", map[string]any{"title": "Swim"})
	const ticket = "01JDZ0000000000000000000ZP"
	add(t, ana, trip+"/events", map[string]any{"day": 1, "title": "Train", "starts": "17:10", "note": "Coach 7", "place": "Gare de Lyon", "paper": ticket})
	add(t, ana, trip+"/hikes", map[string]any{"hike": planned("Grand Veymont"), "day": 2})

	want(t, "an editor", bo.Do("POST", trip+"/guests", map[string]string{"name": "Sam"}, nil), http.StatusForbidden, "forbidden_role")
	want(t, "a stranger", cy.Do("POST", trip+"/guests", map[string]string{"name": "Sam"}, nil), http.StatusNotFound)
	for _, name := range []string{" ", strings.Repeat("x", 41)} {
		want(t, "named "+name, ana.Do("POST", trip+"/guests", map[string]string{"name": name}, nil), http.StatusBadRequest, "invalid_guest_name")
	}
	id, sam := w.invited(t, ana, trip, " Sam  Roe ")
	if g := read(t, bo, trip).Guests; len(g) != 1 || g[0].ID != id || g[0].Name != "Sam Roe" || g[0].Until != "2027-06-20" || g[0].SeenAt != nil {
		t.Errorf("guests = %+v", g)
	}
	if r := bo.Do("GET", trip, nil, nil); strings.Contains(r.String(), sam.id) {
		t.Errorf("the secret is told again: %s", r)
	}

	bring := add(t, bo, trip+"/todos", map[string]any{"text": "Bring the kit", "person": id, "due": "2027-06-11"})
	hut := add(t, bo, trip+"/todos", map[string]any{"text": "Book the hut", "person": "ana"})
	poll := add(t, bo, trip+"/polls", map[string]any{"question": "Up at 5:00?"})
	over := add(t, bo, trip+"/polls", map[string]any{"question": "Is it on?"})
	want(t, "close", bo.Do("POST", trip+"/polls/"+over+"/close", map[string]string{}, nil), http.StatusNoContent)
	want(t, "bo wants it", bo.Do("PUT", trip+"/events/"+swim+"/vote", nil, nil), http.StatusNoContent)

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
	for _, no := range []string{"ana", "bo", ticket, "h1", "near", "profile", "walkS", "track", "Book the hut", "Is it on?", "kipitid"} {
		if strings.Contains(r.String(), no) {
			t.Errorf("a guest is told %q: %s", no, r)
		}
	}
	if r.Header.Get("Cache-Control") != "no-store" {
		t.Errorf("headers = %v", r.Header)
	}

	option := v.Polls[0].Options[0].ID
	which := add(t, bo, trip+"/polls", map[string]any{"question": "Which hut?", "choices": []string{"Merle", "Camp"}})
	if v, _ = see(t, sam); v.Polls[0].ID != which || v.Polls[0].Options[1].Text != "Camp" {
		t.Errorf("choices = %+v", v.Polls)
	}
	want(t, "close it", bo.Do("POST", trip+"/polls/"+which+"/close", map[string]string{}, nil), http.StatusNoContent)
	answer := func(a string) backendtest.Response {
		return sam.Do("PUT", "/api/public/guest/polls/"+poll+"/answers", map[string]string{option: a}, nil)
	}
	want(t, "sam wants it", sam.Do("PUT", "/api/public/guest/events/"+swim+"/vote", nil, nil), http.StatusNoContent)
	want(t, "sam says maybe", answer("maybe"), http.StatusBadRequest, "invalid_answer")
	want(t, "sam says no", answer("no"), http.StatusNoContent)
	want(t, "sam says yes", answer("yes"), http.StatusNoContent)
	want(t, "a closed one", sam.Do("PUT", "/api/public/guest/polls/"+over+"/answers", map[string]string{}, nil), http.StatusConflict, "poll_closed")
	want(t, "sam has it", sam.Do("PUT", "/api/public/guest/todos/"+bring+"/done", map[string]bool{"done": true}, nil), http.StatusNoContent)
	want(t, "ana's to-do", sam.Do("PUT", "/api/public/guest/todos/"+hut+"/done", map[string]bool{"done": true}, nil), http.StatusNotFound)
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
	want(t, "sam changes their mind", sam.Do("DELETE", "/api/public/guest/events/"+swim+"/vote", nil, nil), http.StatusNoContent)
	want(t, "and wants it", sam.Do("PUT", "/api/public/guest/events/"+swim+"/vote", nil, nil), http.StatusNoContent)

	// The secret opens nothing else, and nothing of another trip.
	for _, path := range []string{trip, trip + "/card", trip + "/walks", "/api/me/calendar"} {
		if r := sam.Do("GET", path, nil, nil); r.Status != http.StatusUnauthorized {
			t.Errorf("%s as a guest: %d %s", path, r.Status, r)
		}
	}
	other := w.trip(bo, "Bo's", days{})
	dive := add(t, bo, other+"/events", map[string]any{"title": "Dive"})
	why := add(t, bo, other+"/polls", map[string]any{"question": "Why?"})
	want(t, "another trip's event", sam.Do("PUT", "/api/public/guest/events/"+dive+"/vote", nil, nil), http.StatusNotFound)
	want(t, "another trip's poll", sam.Do("PUT", "/api/public/guest/polls/"+why+"/answers", map[string]string{}, nil), http.StatusNotFound)
	want(t, "another trip's guest", bo.Do("DELETE", other+"/guests/"+id, nil, nil), http.StatusNotFound)
	want(t, "another trip's guest's link", bo.Do("POST", other+"/guests/"+id+"/link", nil, nil), http.StatusNotFound)
	want(t, "another trip's guest's to-do", bo.Do("POST", other+"/todos", map[string]any{"text": "x", "person": id}, nil), http.StatusBadRequest, "not_member")

	// A to-do goes from a guest to a member, and back.
	give := func(who string, version int) {
		t.Helper()
		want(t, "to "+who, bo.Do("PUT", trip+"/todos/"+bring, map[string]any{"text": "Bring the kit", "person": who, "version": version}, nil), http.StatusNoContent)
		if p := read(t, bo, trip); p.Todos[1].Person != who {
			t.Errorf("person = %q, want %q", p.Todos[1].Person, who)
		}
	}
	give("bo", 1)
	give(id, 2)

	// A trip made from it leaves its guests.
	next := w.trip(ana, "Next", days{}, "bo")
	want(t, "again", ana.Do("POST", next+"/again", map[string]any{"from": idOf(trip), "todos": true, "ideas": true}, nil), http.StatusNoContent)
	if p := read(t, ana, next); len(p.Guests) != 0 || len(p.Todos) != 2 || p.Todos[1].Person != "" || len(p.Events[0].Votes) != 0 {
		t.Errorf("made again = %+v", p)
	}

	want(t, "bo renews", bo.Do("POST", trip+"/guests/"+id+"/link", nil, nil), http.StatusForbidden, "forbidden_role")
	var made guests.Made
	want(t, "ana renews", ana.Do("POST", trip+"/guests/"+id+"/link", nil, &made), http.StatusCreated)
	want(t, "the link before", sam.Do("GET", "/api/public/guest", nil, nil), http.StatusNotFound, "guest_link_over")
	sam = w.guest(t, made.Token)
	if v, _ := see(t, sam); !v.Events[0].Mine {
		t.Errorf("with a new link = %+v", v.Events[0])
	}
	want(t, "bo removes", bo.Do("DELETE", trip+"/guests/"+id, nil, nil), http.StatusForbidden, "forbidden_role")
	want(t, "ana removes", ana.Do("DELETE", trip+"/guests/"+id, nil, nil), http.StatusNoContent)
	p = read(t, bo, trip)
	if len(p.Guests) != 0 || len(p.Events[0].Votes) != 1 || len(p.Polls[0].Options[0].Answers) != 0 || len(p.Todos) != 2 || p.Todos[1].Person != "" {
		t.Errorf("without sam = %+v", p)
	}
	for _, route := range []string{"PUT /api/public/guest/events/" + swim + "/vote", "PUT /api/public/guest/todos/" + bring + "/done", "PUT /api/public/guest/polls/" + poll + "/answers", "GET /api/public/guest"} {
		method, path, _ := strings.Cut(route, " ")
		want(t, route+" once out", sam.Do(method, path, "{}", nil), http.StatusNotFound, "guest_link_over")
	}
	want(t, "no secret", w.With("").Do("GET", "/api/public/guest", nil, nil), http.StatusNotFound, "guest_link_over")
}

// A link works until a week after the trip, wherever its dates go; a month without dates; and not once nobody is left to
// take the guest out.
func TestJourneyGuestLinkEnds(t *testing.T) {
	w := newTestApp(t)
	ana := w.friends("ana", "bo")[0]
	trip := w.trip(ana, "Belledonne", days{"2027-06-11", "2027-06-13", "Europe/Paris"})
	at := func(s string) { w.clock.set(t, s) }
	at("2027-06-01T12:00:00Z")
	id, sam := w.invited(t, ana, trip, "Sam")
	at("2027-06-20T21:59:00Z") // 23:59 in Paris
	see(t, sam)
	at("2027-06-20T22:00:00Z")
	want(t, "the day after", sam.Do("GET", "/api/public/guest", nil, nil), http.StatusNotFound, "guest_link_over")
	want(t, "voting then", sam.Do("PUT", "/api/public/guest/events/x/vote", nil, nil), http.StatusNotFound, "guest_link_over")
	want(t, "a new guest then", ana.Do("POST", trip+"/guests", map[string]string{"name": "Kim"}, nil), http.StatusBadRequest, "guest_trip_over")
	want(t, "a new link then", ana.Do("POST", trip+"/guests/"+id+"/link", nil, nil), http.StatusBadRequest, "guest_trip_over")
	starts, ends := "2027-06-18", "2027-06-20" // the trip, a week later
	w.edit(ana, trip, spaces.Change{Starts: &starts, Ends: &ends})
	if v, _ := see(t, sam); v.Until != "2027-06-27" {
		t.Errorf("until %s", v.Until)
	}

	someday := w.trip(ana, "Someday", days{})
	_, kim := w.invited(t, ana, someday, "Kim")
	if v, _ := see(t, kim); v.Until != "2027-07-20" {
		t.Errorf("without dates, until %s", v.Until)
	}
	at("2027-07-21T00:00:00Z")
	want(t, "a month later", kim.Do("GET", "/api/public/guest", nil, nil), http.StatusNotFound, "guest_link_over")

	at("2027-06-21T12:00:00Z")
	w.Act(func(s *spaces.Service) error { return s.Delete(t.Context(), "ana", idOf(someday)) })
	want(t, "a trip no more", kim.Do("GET", "/api/public/guest", nil, nil), http.StatusNotFound, "guest_link_over")
	w.DeleteUser("ana")
	w.Pull()
	want(t, "nobody left", sam.Do("GET", "/api/public/guest", nil, nil), http.StatusNotFound, "guest_link_over")
}
