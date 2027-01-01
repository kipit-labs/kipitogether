package main

// A trip, from making it to the day before leaving, connected to kipitid or not.

import (
	"net/http"
	"slices"
	"strings"
	"testing"
	"time"

	kipitid "github.com/kipit-labs/kipitid/client"
	"github.com/kipit-labs/kipitid/social/spaces"

	"github.com/kipit-labs/kipitogether/internal/domain"
)

// add makes something and returns its id.
func add(t *testing.T, c *client, path string, body map[string]any) string {
	t.Helper()
	var out struct{ ID string }
	want(t, "add to "+path, c.do("POST", path, body, &out), http.StatusCreated)
	return out.ID
}

// newTrip makes a trip and returns its path.
func newTrip(t *testing.T, c *client, body map[string]any) string {
	t.Helper()
	return "/api/trips/" + add(t, c, "/api/trips", body)
}

func read(t *testing.T, c *client, trip string) domain.Plan {
	t.Helper()
	var p domain.Plan
	want(t, "read "+trip, c.do("GET", trip, nil, &p), http.StatusOK)
	return p
}

// titles are the plan's events by day: "0" the ideas.
func titles(p domain.Plan, day int) string {
	var out []string
	for _, e := range p.Events {
		if e.Day == day {
			out = append(out, e.Title)
		}
	}
	return strings.Join(out, ", ")
}

// friends signs people in, each a friend of the first.
func (w *world) friends(names ...string) []*client {
	w.t.Helper()
	out := []*client{}
	for i, n := range names {
		out = append(out, w.signIn("sub-"+strings.ToLower(n), n))
		if i > 0 {
			if err := w.k.Befriend("sub-"+strings.ToLower(names[0]), "sub-"+strings.ToLower(n), true); err != nil {
				w.t.Fatal(err)
			}
		}
	}
	w.pull()
	return out
}

// join puts someone in trip by owner.
func (w *world) join(owner *client, trip, name string, role spaces.Role) {
	w.t.Helper()
	want(w.t, name+" added", owner.do("PUT", trip+"/members/"+w.idOf("sub-"+name), map[string]any{"role": role}, nil), http.StatusNoContent)
}

// A trip made connected is a space at kipitid, and what changes of it anywhere reaches here: its members, its name, its
// dates. Someone taken out sees it no more.
func TestJourneyTripAtKipitid(t *testing.T) {
	w := connected(t)
	c := w.friends("Ana", "Bo", "Cy")
	ana, bo, cy := c[0], c[1], c[2]
	trip := newTrip(t, ana, map[string]any{"name": " Belledonne  weekend ", "timeZone": "Europe/Paris"})
	there := w.k.Spaces()
	if len(there) != 1 || there[0].Name != "Belledonne weekend" || there[0].Kind != spaces.Trip || len(there[0].Members) != 1 {
		t.Fatalf("at kipitid = %+v", there)
	}
	want(t, "bo, not in it", bo.do("GET", trip, nil, nil), http.StatusNotFound)
	w.join(ana, trip, "bo", spaces.Editor)
	w.join(ana, trip, "cy", spaces.Viewer)
	want(t, "bo's friend no one", bo.do("PUT", trip+"/members/"+w.idOf("sub-cy"), map[string]any{"role": "owner"}, nil), http.StatusForbidden, "forbidden_role")
	want(t, "a stranger", ana.do("PUT", trip+"/members/01JDZ0000000000000000000ZY", map[string]any{"role": "viewer"}, nil), http.StatusBadRequest, "not_friend")

	want(t, "bo sets the dates", bo.do("PATCH", trip, map[string]any{"starts": "2027-06-11", "ends": "2027-06-13"}, nil), http.StatusNoContent)
	want(t, "bo renames it", bo.do("PATCH", trip, map[string]any{"name": "Mine"}, nil), http.StatusForbidden, "forbidden_role")
	want(t, "a zone of nowhere", bo.do("PATCH", trip, map[string]any{"timeZone": "Mars/Base"}, nil), http.StatusBadRequest, "invalid_time_zone")
	want(t, "cy sets the zone", cy.do("PATCH", trip, map[string]any{"timeZone": "UTC"}, nil), http.StatusForbidden, "forbidden_role")
	p := read(t, cy, trip)
	if p.Starts != "2027-06-11" || p.Ends != "2027-06-13" || p.TimeZone != "Europe/Paris" || p.Role != spaces.Viewer || len(p.Members) != 3 ||
		p.Members[0].Person.Name != "Ana" || p.Members[1].Role != spaces.Editor {
		t.Errorf("cy reads %+v", p)
	}

	// Another app's change, and a space that isn't a trip.
	if err := w.k.ActOnSpaces(func(s *spaces.Service) error {
		name := "Belledonne"
		if err := s.Edit(t.Context(), "sub-ana", there[0].ID, spaces.Change{Name: &name}); err != nil {
			return err
		}
		_, err := s.Create(t.Context(), "sub-ana", spaces.Space{Name: "Flat", Kind: spaces.Flat})
		return err
	}); err != nil {
		t.Fatal(err)
	}
	w.pull()
	var list []domain.Trip
	want(t, "trips", ana.do("GET", "/api/trips", nil, &list), http.StatusOK)
	if len(list) != 1 || list[0].Name != "Belledonne" || list[0].TimeZone != "Europe/Paris" {
		t.Errorf("ana's trips = %+v", list)
	}

	want(t, "the last owner leaves", ana.do("DELETE", trip+"/members/"+w.idOf("sub-ana"), nil, nil), http.StatusBadRequest, "last_space_owner")
	want(t, "cy leaves", cy.do("DELETE", trip+"/members/"+w.idOf("sub-cy"), nil, nil), http.StatusNoContent)
	want(t, "cy, out", cy.do("GET", trip, nil, nil), http.StatusNotFound)
	want(t, "bo deletes it", bo.do("DELETE", trip, nil, nil), http.StatusForbidden, "forbidden_role")
}

// The trip deleted here goes, plan and all, and at kipitid; deleted in another app, its plan stays, the app's own from then
// on.
func TestJourneyTripDeleted(t *testing.T) {
	w := connected(t)
	c := w.friends("Ana", "Bo")
	ana, bo := c[0], c[1]
	trip := newTrip(t, ana, map[string]any{"name": "One"})
	want(t, "delete", ana.do("DELETE", trip, nil, nil), http.StatusNoContent)
	want(t, "deleted", ana.do("GET", trip, nil, nil), http.StatusNotFound)
	if left := w.k.Spaces(); len(left) != 0 {
		t.Errorf("at kipitid = %+v", left)
	}

	trip = newTrip(t, ana, map[string]any{"name": "Two"})
	w.join(ana, trip, "bo", spaces.Editor)
	add(t, ana, trip+"/events", map[string]any{"title": "Swim"})
	space := w.k.Spaces()[0].ID
	if err := w.k.ActOnSpaces(func(s *spaces.Service) error { return s.Delete(t.Context(), "sub-ana", space) }); err != nil {
		t.Fatal(err)
	}
	w.pull()
	if p := read(t, bo, trip); titles(p, 0) != "Swim" || len(p.Members) != 2 {
		t.Errorf("deleted elsewhere = %+v", p)
	}
	want(t, "ana still runs it", ana.do("PATCH", trip, map[string]any{"name": "Two again"}, nil), http.StatusNoContent)
	if left := w.k.Spaces(); len(left) != 0 {
		t.Errorf("back at kipitid = %+v", left)
	}
}

// Without kipitid, trips are the app's own.
func TestJourneyTripAlone(t *testing.T) {
	app := newTestApp(t)
	admin := app.setUp(t)
	ana := app.join(t, admin, "ana@kipitogether.test", "Ana")
	trip := newTrip(t, ana, map[string]any{"name": "Vercors", "starts": "2027-06-11", "ends": "2027-06-13"})
	want(t, "someone else's", admin.do("GET", trip, nil, nil), http.StatusNotFound)
	want(t, "someone else's to delete", admin.do("DELETE", trip, nil, nil), http.StatusNotFound)
	want(t, "no friends here", ana.do("PUT", trip+"/members/"+userID(t, admin), map[string]any{"role": "viewer"}, nil), http.StatusBadRequest, "not_friend")
	want(t, "no name", ana.do("POST", "/api/trips", map[string]any{"name": " "}, nil), http.StatusBadRequest, "invalid_space_name")
	want(t, "backwards", ana.do("PATCH", trip, map[string]any{"ends": "2027-06-01"}, nil), http.StatusBadRequest, "invalid_space_dates")
	want(t, "archived", ana.do("PATCH", trip, map[string]any{"archived": true}, nil), http.StatusNoContent)
	if p := read(t, ana, trip); p.ArchivedAt == nil || p.Name != "Vercors" {
		t.Errorf("archived = %+v", p)
	}
	want(t, "deleted", ana.do("DELETE", trip, nil, nil), http.StatusNoContent)
	want(t, "gone", ana.do("GET", trip, nil, nil), http.StatusNotFound)
}

// Friends fill the days: ideas voted for and put on a day, times kept in order, a save over a newer version refused, the
// others told of a changed time only when asked to. A viewer reads and votes.
func TestJourneyPlan(t *testing.T) {
	w := connected(t)
	c := w.friends("Ana", "Bo", "Cy")
	ana, bo, cy := c[0], c[1], c[2]
	trip := newTrip(t, ana, map[string]any{"name": "Belledonne", "starts": "2027-06-11", "ends": "2027-06-13"})
	w.join(ana, trip, "bo", spaces.Editor)
	w.join(ana, trip, "cy", spaces.Viewer)
	notified(t, bo, "bo")
	notified(t, cy, "cy")
	notified(t, ana, "ana")

	swim := add(t, bo, trip+"/events", map[string]any{"title": "Swim in the lake"})
	train := add(t, ana, trip+"/events", map[string]any{"day": 1, "title": "Train", "starts": "17:10", "place": "Gare de Lyon"})
	add(t, ana, trip+"/events", map[string]any{"day": 1, "title": "Dinner"})
	add(t, ana, trip+"/events", map[string]any{"day": 1, "title": "Gîte", "starts": "22:30", "ends": "08:00"})
	want(t, "cy wants to swim", cy.do("PUT", trip+"/events/"+swim+"/vote", nil, nil), http.StatusNoContent)
	want(t, "cy adds an event", cy.do("POST", trip+"/events", map[string]any{"title": "x"}, nil), http.StatusForbidden, "forbidden_role")
	p := read(t, cy, trip)
	if titles(p, 0) != "Swim in the lake" || titles(p, 1) != "Train, Dinner, Gîte" || !slices.Equal(p.Events[0].Votes, []string{w.idOf("sub-cy")}) {
		t.Errorf("plan = %+v", p.Events)
	}

	put := func(c *client, id string, body map[string]any) response {
		return c.do("PUT", trip+"/events/"+id, body, nil)
	}
	want(t, "swim before dinner", put(ana, swim, map[string]any{"day": 1, "title": "Swim", "version": 1, "before": p.Events[2].ID}), http.StatusNoContent)
	if p := read(t, ana, trip); titles(p, 1) != "Train, Swim, Dinner, Gîte" || len(p.Events[1].Votes) != 1 {
		t.Errorf("day 1 = %s", titles(p, 1))
	}
	want(t, "over a newer version", put(bo, swim, map[string]any{"day": 2, "title": "Swim", "version": 1}), http.StatusConflict, "changed_since")
	if got := w.app.sentPushes(); len(got) != 0 {
		t.Errorf("told of an edit nobody said to tell: %v", got)
	}
	want(t, "a later train", put(bo, train, map[string]any{"day": 1, "title": "Train", "starts": "23:00", "place": "Gare de Lyon", "version": 1, "tell": true}), http.StatusNoContent)
	if p := read(t, ana, trip); titles(p, 1) != "Gîte, Swim, Dinner, Train" {
		t.Errorf("with a later train = %s", titles(p, 1))
	}
	id := strings.TrimPrefix(trip, "/api/trips/")
	if got := w.app.sentPushes(); len(got) != 2 || got["ana"] != (domain.PushMessage{Title: "Changed: Train", Body: "Fri 11 June, 23:00, Gare de Lyon",
		URL: "/trips/" + id + "/plan", Tag: "event-" + train}) || got["cy"].Title == "" {
		t.Errorf("pushes = %+v", got)
	}
	want(t, "only its note", put(bo, train, map[string]any{"day": 1, "title": "Train", "starts": "23:00", "place": "Gare de Lyon", "note": "Coach 7", "version": 2, "tell": true}), http.StatusNoContent)
	if got := w.app.sentPushes(); len(got) != 0 {
		t.Errorf("told of a note: %v", got)
	}

	for what, bad := range map[string]struct {
		code string
		body map[string]any
	}{
		"no title":         {"invalid_title", map[string]any{"title": " "}},
		"a long note":      {"text_too_long", map[string]any{"title": "x", "note": strings.Repeat("x", 2001)}},
		"day 400":          {"invalid_day", map[string]any{"title": "x", "day": 400}},
		"9 o'clock":        {"invalid_times", map[string]any{"title": "x", "starts": "9:00"}},
		"an end, no start": {"invalid_times", map[string]any{"title": "x", "ends": "09:00"}},
		"no length":        {"invalid_times", map[string]any{"title": "x", "starts": "09:00", "ends": "09:00"}},
	} {
		want(t, what, ana.do("POST", trip+"/events", bad.body, nil), http.StatusBadRequest, bad.code)
	}

	// What is in one trip isn't reached through another.
	other := newTrip(t, bo, map[string]any{"name": "Bo's"})
	want(t, "through another trip", bo.do("PUT", other+"/events/"+train, map[string]any{"title": "Mine", "version": 3}, nil), http.StatusNotFound)
	want(t, "deleted through another trip", bo.do("DELETE", other+"/events/"+train, nil, nil), http.StatusNotFound)
	want(t, "voted through another trip", bo.do("PUT", other+"/events/"+train+"/vote", nil, nil), http.StatusNotFound)
	want(t, "deleted", bo.do("DELETE", trip+"/events/"+train, nil, nil), http.StatusNoContent)
	want(t, "cy changes their mind", cy.do("DELETE", trip+"/events/"+swim+"/vote", nil, nil), http.StatusNoContent)
	if p := read(t, ana, trip); titles(p, 1) != "Gîte, Swim, Dinner" || len(p.Events[1].Votes) != 0 {
		t.Errorf("in the end = %+v", p.Events)
	}
}

// To-dos have a person and a day; whoever has one ticks it off, even a viewer, and hears of it the day before, once.
func TestJourneyTodos(t *testing.T) {
	w := connected(t)
	c := w.friends("Ana", "Bo", "Cy")
	ana, bo, cy := c[0], c[1], c[2]
	trip := newTrip(t, ana, map[string]any{"name": "Belledonne", "starts": "2027-06-11", "ends": "2027-06-13", "timeZone": "Europe/Paris"})
	w.join(ana, trip, "cy", spaces.Viewer)
	notified(t, ana, "ana")
	notified(t, cy, "cy")
	w.k.SetUser(kipitid.User{Subject: "sub-cy", Name: "Cy", Language: "fr"})
	w.pull()

	want(t, "for someone not in it", ana.do("POST", trip+"/todos", map[string]any{"text": "x", "person": w.idOf("sub-bo")}, nil), http.StatusBadRequest, "not_member")
	want(t, "by no day", ana.do("POST", trip+"/todos", map[string]any{"text": "x", "due": "soon"}, nil), http.StatusBadRequest, "invalid_due")
	hut := add(t, ana, trip+"/todos", map[string]any{"text": "Book the hut"})
	bus := add(t, ana, trip+"/todos", map[string]any{"text": "Check the bus", "person": w.idOf("sub-cy"), "due": "2027-06-10"})
	want(t, "bo's, not in it", bo.do("PUT", trip+"/todos/"+hut+"/done", map[string]any{"done": true}, nil), http.StatusNotFound)
	want(t, "someone else's", cy.do("PUT", trip+"/todos/"+hut+"/done", map[string]any{"done": true}, nil), http.StatusForbidden, "forbidden_role")

	at := func(s string) map[string]domain.PushMessage {
		t.Helper()
		when, err := time.Parse(time.RFC3339, s)
		if err != nil {
			t.Fatal(err)
		}
		w.app.clock.set(when)
		if err := w.app.remind(t.Context()); err != nil {
			t.Fatal(err)
		}
		return w.app.sentPushes()
	}
	if got := at("2027-06-09T06:59:00Z"); len(got) != 0 { // 8:59 in Paris
		t.Errorf("too early: %v", got)
	}
	if got := at("2027-06-09T07:00:00Z"); len(got) != 1 || got["cy"].Title != "À faire d'ici demain" || got["cy"].Body != "Check the bus (Belledonne)" {
		t.Errorf("the day before = %+v", got)
	}
	if got := at("2027-06-09T18:00:00Z"); len(got) != 0 {
		t.Errorf("twice: %v", got)
	}
	want(t, "a day later", ana.do("PUT", trip+"/todos/"+bus, map[string]any{"text": "Check the bus", "person": w.idOf("sub-cy"), "due": "2027-06-11", "version": 1}, nil), http.StatusNoContent)
	want(t, "over a newer version", ana.do("PUT", trip+"/todos/"+bus, map[string]any{"text": "x", "version": 1}, nil), http.StatusConflict, "changed_since")
	want(t, "cy did it", cy.do("PUT", trip+"/todos/"+bus+"/done", map[string]any{"done": true}, nil), http.StatusNoContent)
	if got := at("2027-06-10T09:00:00Z"); len(got) != 2 || got["ana"].Title != "Belledonne starts tomorrow" || got["cy"].Title != "Belledonne commence demain" {
		t.Errorf("the eve = %+v", got)
	}
	if got := at("2027-06-10T10:00:00Z"); len(got) != 0 {
		t.Errorf("the eve, twice: %v", got)
	}

	p := read(t, ana, trip)
	if len(p.Todos) != 2 || p.Todos[0].ID != hut || !p.Todos[1].Done || p.Todos[1].Version != 2 {
		t.Errorf("todos = %+v", p.Todos)
	}
	// Someone who left has no to-do; it is there for someone else.
	want(t, "cy leaves", cy.do("DELETE", trip+"/members/"+w.idOf("sub-cy"), nil, nil), http.StatusNoContent)
	if p := read(t, ana, trip); p.Todos[1].Person != "" {
		t.Errorf("cy's to-do = %+v", p.Todos[1])
	}
	want(t, "deleted", ana.do("DELETE", trip+"/todos/"+hut, nil, nil), http.StatusNoContent)
	want(t, "deleted again", ana.do("DELETE", trip+"/todos/"+hut, nil, nil), http.StatusNotFound)
}

// The friends choose the dates in a poll: each says yes, maybe or no to each, those who don't are nudged once a day, and
// the dates chosen are the trip's, at kipitid too. The days keep their events.
func TestJourneyPolls(t *testing.T) {
	w := connected(t)
	c := w.friends("Ana", "Bo", "Cy")
	ana, bo, cy := c[0], c[1], c[2]
	trip := newTrip(t, ana, map[string]any{"name": "Belledonne"})
	w.join(ana, trip, "bo", spaces.Editor)
	w.join(ana, trip, "cy", spaces.Viewer)
	for name, c := range map[string]*client{"ana": ana, "bo": bo, "cy": cy} {
		notified(t, c, name)
	}
	add(t, ana, trip+"/events", map[string]any{"day": 2, "title": "Hike"})

	may, june := map[string]string{"starts": "2027-05-28", "ends": "2027-05-30"}, map[string]string{"starts": "2027-06-11", "ends": "2027-06-13"}
	ask := map[string]any{"question": "Which weekend?", "dates": []any{may, june}}
	want(t, "cy asks", cy.do("POST", trip+"/polls", ask, nil), http.StatusForbidden, "forbidden_role")
	for what, dates := range map[string][]any{"one": {may}, "twice the same": {may, may}, "backwards": {may, map[string]string{"starts": "2027-06-13", "ends": "2027-06-11"}},
		"eleven": slices.Repeat([]any{may}, 11)} {
		want(t, what, ana.do("POST", trip+"/polls", map[string]any{"question": "Which?", "dates": dates}, nil), http.StatusBadRequest, "invalid_poll_dates")
	}
	id := add(t, ana, trip+"/polls", ask)
	if got := w.app.sentPushes(); len(got) != 2 || got["cy"].Title != "Ana asks" || got["cy"].Body != "Which weekend? (Belledonne)" {
		t.Errorf("asked = %+v", got)
	}
	poll := trip + "/polls/" + id
	options := read(t, cy, trip).Polls[0].Options
	answer := func(c *client, a map[string]string) response { return c.do("PUT", poll+"/answers", a, nil) }
	want(t, "ana answers", answer(ana, map[string]string{options[0].ID: "no", options[1].ID: "yes"}), http.StatusNoContent)
	want(t, "cy answers one", answer(cy, map[string]string{options[1].ID: "maybe"}), http.StatusNoContent)
	want(t, "cy changes it", answer(cy, map[string]string{options[1].ID: "yes"}), http.StatusNoContent)
	want(t, "no answer", answer(cy, map[string]string{options[1].ID: "perhaps"}), http.StatusBadRequest, "invalid_answer")
	want(t, "no option", answer(cy, map[string]string{"nope": "yes"}), http.StatusNotFound)

	want(t, "cy nudges", cy.do("POST", poll+"/nudge", nil, nil), http.StatusForbidden, "forbidden_role")
	want(t, "ana nudges", ana.do("POST", poll+"/nudge", nil, nil), http.StatusNoContent)
	if got := w.app.sentPushes(); len(got) != 2 || got["bo"].Title != "Ana is waiting for your answer" || got["cy"].Title == "" {
		t.Errorf("nudged = %+v", got)
	}
	want(t, "ana nudges again", ana.do("POST", poll+"/nudge", nil, nil), http.StatusTooManyRequests, "nudged_already")
	w.app.clock.set(time.Now().Add(25 * time.Hour))
	want(t, "ana nudges the day after", ana.do("POST", poll+"/nudge", nil, nil), http.StatusNoContent)

	want(t, "cy chooses", cy.do("POST", poll+"/close", map[string]string{"choice": options[1].ID}, nil), http.StatusForbidden, "forbidden_role")
	want(t, "a date of no poll", bo.do("POST", poll+"/close", map[string]string{"choice": "nope"}, nil), http.StatusBadRequest, "invalid_choice")
	want(t, "bo chooses", bo.do("POST", poll+"/close", map[string]string{"choice": options[1].ID}, nil), http.StatusNoContent)
	want(t, "an answer too late", answer(bo, map[string]string{options[0].ID: "yes"}), http.StatusConflict, "poll_closed")
	p := read(t, ana, trip)
	if p.Starts != "2027-06-11" || p.Ends != "2027-06-13" || !p.Polls[0].Closed || p.Polls[0].Chosen != options[1].ID || titles(p, 2) != "Hike" ||
		p.Date(2) != "2027-06-12" || p.Polls[0].Options[1].Answers[w.idOf("sub-cy")] != domain.Yes {
		t.Errorf("chosen = %+v", p)
	}
	if there := w.k.Spaces(); there[0].Starts != "2027-06-11" {
		t.Errorf("at kipitid = %+v", there)
	}

	// A poll of choices: the one picked is said, and the trip's dates stay.
	hut := map[string]any{"question": "Which hut?", "choices": []string{"Refuge du Merle", " Camp by the lake "}}
	want(t, "cy asks for choices", cy.do("POST", trip+"/polls", hut, nil), http.StatusForbidden, "forbidden_role")
	for what, choices := range map[string][]string{"one": {"A"}, "twice the same": {"A", " A"}, "an empty one": {"A", " "}, "a long one": {"A", strings.Repeat("b", 121)},
		"eleven": strings.Split("abcdefghijk", "")} {
		want(t, what, ana.do("POST", trip+"/polls", map[string]any{"question": "Which?", "choices": choices}, nil), http.StatusBadRequest, "invalid_poll_choices")
	}
	want(t, "both", ana.do("POST", trip+"/polls", map[string]any{"question": "Which?", "dates": []any{may, june}, "choices": []string{"A", "B"}}, nil), http.StatusBadRequest, "invalid_poll_choices")
	hutID := add(t, bo, trip+"/polls", hut)
	which := read(t, cy, trip).Polls[0]
	if which.Dates || len(which.Options) != 2 || which.Options[0].Text != "Refuge du Merle" || which.Options[1].Text != "Camp by the lake" {
		t.Fatalf("choices = %+v", which)
	}
	merle, camp := which.Options[0].ID, which.Options[1].ID
	want(t, "maybe a hut", cy.do("PUT", trip+"/polls/"+hutID+"/answers", map[string]string{merle: "maybe"}, nil), http.StatusBadRequest, "invalid_answer")
	want(t, "a hut", cy.do("PUT", trip+"/polls/"+hutID+"/answers", map[string]string{merle: "yes", camp: "no"}, nil), http.StatusNoContent)
	want(t, "choose it", bo.do("POST", trip+"/polls/"+hutID+"/close", map[string]string{"choice": merle}, nil), http.StatusNoContent)
	if p := read(t, ana, trip); p.Starts != "2027-06-11" || !p.Polls[0].Closed || p.Polls[0].Chosen != merle || p.Polls[0].Options[0].Answers[w.idOf("sub-cy")] != domain.Yes {
		t.Errorf("hut chosen = %+v", p)
	}
	want(t, "hut deleted", bo.do("DELETE", trip+"/polls/"+hutID, nil, nil), http.StatusNoContent)

	// A yes / no question.
	sunrise := trip + "/polls/" + add(t, bo, trip+"/polls", map[string]any{"question": "Up at 5:00?"})
	q := read(t, cy, trip).Polls[0]
	if q.Dates || len(q.Options) != 1 || q.By != w.idOf("sub-bo") {
		t.Fatalf("question = %+v", q)
	}
	want(t, "maybe", cy.do("PUT", sunrise+"/answers", map[string]string{q.Options[0].ID: "maybe"}, nil), http.StatusBadRequest, "invalid_answer")
	want(t, "yes", cy.do("PUT", sunrise+"/answers", map[string]string{q.Options[0].ID: "yes"}, nil), http.StatusNoContent)
	want(t, "a choice of none", ana.do("POST", sunrise+"/close", map[string]string{"choice": q.Options[0].ID}, nil), http.StatusBadRequest, "invalid_choice")
	want(t, "closed", ana.do("POST", sunrise+"/close", map[string]string{}, nil), http.StatusNoContent)
	want(t, "deleted", ana.do("DELETE", sunrise, nil, nil), http.StatusNoContent)
	if p := read(t, ana, trip); len(p.Polls) != 1 {
		t.Errorf("polls = %+v", p.Polls)
	}
}

// A calendar app reads the person's trips behind a secret link, which they can change or take away.
func TestJourneyCalendar(t *testing.T) {
	w := connected(t)
	c := w.friends("Ana", "Bo")
	ana, bo := c[0], c[1]
	trip := newTrip(t, ana, map[string]any{"name": "Belledonne", "starts": "2027-06-11", "ends": "2027-06-13", "timeZone": "Europe/Paris"})
	add(t, ana, trip+"/events", map[string]any{"day": 1, "title": "Gîte, les Airelles", "starts": "22:30", "ends": "08:00", "place": "Le Rivier", "note": "Door code\nin the booking"})
	add(t, ana, trip+"/events", map[string]any{"title": "An idea"})
	newTrip(t, bo, map[string]any{"name": "Bo's", "starts": "2027-06-11", "ends": "2027-06-11"})

	link := func(method string) string {
		t.Helper()
		var out struct{ Link string }
		want(t, method+" the link", ana.do(method, "/api/me/calendar", nil, &out), http.StatusOK)
		return strings.TrimPrefix(out.Link, appURL)
	}
	if got := link("GET"); got != "" {
		t.Errorf("a link nobody asked for: %s", got)
	}
	first := link("POST")
	anon := w.app.client(t)
	r := anon.do("GET", first, nil, nil)
	want(t, "the calendar", r, http.StatusOK)
	for _, line := range []string{"SUMMARY:Belledonne", "DTSTART;VALUE=DATE:20270611", "DTEND;VALUE=DATE:20270614", `SUMMARY:Gîte\, les Airelles`,
		"DTSTART:20270611T203000Z", "DTEND:20270612T060000Z", "LOCATION:Le Rivier", `DESCRIPTION:Door code\nin the booking`} {
		if !strings.Contains(r.String(), line+"\r\n") {
			t.Errorf("no %s in\n%s", line, r)
		}
	}
	if r.header.Get("Content-Type") != "text/calendar; charset=utf-8" || strings.Contains(r.String(), "An idea") || strings.Contains(r.String(), "Bo's") {
		t.Errorf("%v\n%s", r.header, r)
	}

	second := link("POST")
	want(t, "the link before", anon.do("GET", first, nil, nil), http.StatusNotFound)
	want(t, "the new one", anon.do("GET", second, nil, nil), http.StatusOK)
	w.k.SetUser(kipitid.User{Subject: "sub-ana", Name: "Ana", Banned: true})
	w.pull()
	want(t, "banned", anon.do("GET", second, nil, nil), http.StatusNotFound)
	w.k.SetUser(kipitid.User{Subject: "sub-ana", Name: "Ana"})
	w.pull()
	ana = w.signIn("sub-ana", "Ana")
	want(t, "taken away", ana.do("DELETE", "/api/me/calendar", nil, nil), http.StatusNoContent)
	want(t, "no more", anon.do("GET", second, nil, nil), http.StatusNotFound)
}
