package main

// A trip, from making it to the day before leaving, connected to kipitid or not.

import (
	"net/http"
	"slices"
	"strings"
	"testing"
	"time"

	kipitid "github.com/kipit-labs/kipitid/client"
	"github.com/kipit-labs/kipitid/client/backend/backendtest"
	"github.com/kipit-labs/kipitid/social/spaces"

	"github.com/kipit-labs/kipitrip/internal/domain"
)

// A trip is kipitid's group: its members, its name, its dates. Only its time zone is said here. Someone taken out sees it no
// more, and deleted there it goes, plan and all.
func TestJourneyTrip(t *testing.T) {
	w := newTestApp(t)
	c := w.friends("ana", "bo", "cy")
	ana, bo, cy := c[0], c[1], c[2]
	trip := w.trip(ana, "Belledonne weekend", days{"2027-06-11", "2027-06-13", "Europe/Paris"}, "bo")
	want(t, "cy, not in it", cy.Do("GET", trip, nil, nil), http.StatusNotFound)
	w.in(ana, trip, "cy", spaces.Viewer)
	want(t, "a zone of nowhere", bo.Do("PATCH", trip, map[string]any{"timeZone": "Mars/Base"}, nil), http.StatusBadRequest, "invalid_time_zone")
	want(t, "the server's", bo.Do("PATCH", trip, map[string]any{"timeZone": "Local"}, nil), http.StatusBadRequest, "invalid_time_zone")
	want(t, "nothing", bo.Do("PATCH", trip, map[string]any{"name": "Mine"}, nil), http.StatusBadRequest)
	want(t, "cy sets the zone", cy.Do("PATCH", trip, map[string]any{"timeZone": "UTC"}, nil), http.StatusForbidden, "forbidden_role")
	p := read(t, cy, trip)
	if p.Name != "Belledonne weekend" || p.Starts != "2027-06-11" || p.Ends != "2027-06-13" || p.TimeZone != "Europe/Paris" || p.Role != spaces.Viewer ||
		len(p.Members) != 3 || p.Members[0].Person != (domain.Person{ID: "ana", Name: "Ana"}) || p.Members[1].Role != spaces.Editor {
		t.Errorf("cy reads %+v", p)
	}

	name, folded := "Belledonne", true
	w.edit(ana, trip, spaces.Change{Name: &name, Archived: &folded})
	if p := read(t, ana, trip); p.Name != name || p.ArchivedAt == nil || p.TimeZone != "Europe/Paris" {
		t.Errorf("changed there = %+v", p.Trip)
	}
	flat := "/api/groups/" + w.Group("Flat", spaces.Flat, "ana")
	want(t, "a group that is no trip", ana.Do("GET", flat, nil, nil), http.StatusNotFound)
	want(t, "an idea for it", ana.Do("POST", flat+"/events", map[string]any{"title": "x"}, nil), http.StatusNotFound)

	w.out(trip, "cy")
	want(t, "cy, out", cy.Do("GET", trip, nil, nil), http.StatusNotFound)
	w.Act(func(s *spaces.Service) error { return s.Delete(t.Context(), "ana", idOf(trip)) })
	want(t, "deleted", ana.Do("GET", trip, nil, nil), http.StatusNotFound)
	want(t, "nobody", w.With("").Do("GET", trip, nil, nil), http.StatusUnauthorized, "signed_out")
	want(t, "no such route", ana.Do("GET", "/api/trips", nil, nil), http.StatusNotFound)
}

// Friends fill the days: ideas voted for and put on a day, times kept in order, a save over a newer version refused, the
// others told of a changed time only when asked to. A viewer reads and votes.
func TestJourneyPlan(t *testing.T) {
	w := newTestApp(t)
	c := w.friends("ana", "bo", "cy")
	ana, bo, cy := c[0], c[1], c[2]
	trip := w.trip(ana, "Belledonne", days{"2027-06-11", "2027-06-13", ""})
	w.in(ana, trip, "bo", spaces.Editor)
	w.in(ana, trip, "cy", spaces.Viewer)

	swim := add(t, bo, trip+"/events", map[string]any{"title": "Swim in the lake"})
	train := add(t, ana, trip+"/events", map[string]any{"day": 1, "title": "Train", "starts": "17:10", "place": "Gare de Lyon"})
	add(t, ana, trip+"/events", map[string]any{"day": 1, "title": "Dinner"})
	add(t, ana, trip+"/events", map[string]any{"day": 1, "title": "Gîte", "starts": "22:30", "ends": "08:00"})
	want(t, "cy wants to swim", cy.Do("PUT", trip+"/events/"+swim+"/vote", nil, nil), http.StatusNoContent)
	want(t, "cy adds an event", cy.Do("POST", trip+"/events", map[string]any{"title": "x"}, nil), http.StatusForbidden, "forbidden_role")
	p := read(t, cy, trip)
	if titles(p, 0) != "Swim in the lake" || titles(p, 1) != "Train, Dinner, Gîte" || !slices.Equal(p.Events[0].Votes, []string{"cy"}) {
		t.Errorf("plan = %+v", p.Events)
	}

	put := func(c *client, id string, body map[string]any) backendtest.Response {
		return c.Do("PUT", trip+"/events/"+id, body, nil)
	}
	want(t, "swim before dinner", put(ana, swim, map[string]any{"day": 1, "title": "Swim", "version": 1, "before": p.Events[2].ID}), http.StatusNoContent)
	if p := read(t, ana, trip); titles(p, 1) != "Train, Swim, Dinner, Gîte" || len(p.Events[1].Votes) != 1 {
		t.Errorf("day 1 = %s", titles(p, 1))
	}
	want(t, "over a newer version", put(bo, swim, map[string]any{"day": 2, "title": "Swim", "version": 1}), http.StatusConflict, "changed_since")
	want(t, "a later train", put(bo, train, map[string]any{"day": 1, "title": "Train", "starts": "23:00", "place": "Gare de Lyon", "version": 1, "tell": true}), http.StatusNoContent)
	if p := read(t, ana, trip); titles(p, 1) != "Gîte, Swim, Dinner, Train" {
		t.Errorf("with a later train = %s", titles(p, 1))
	}
	w.Told("moved", "moved by bo, Train")
	if n := w.Notices()[0]; n.Thing != train || n.SpaceID != idOf(trip) || !slices.Equal(n.To, []string{"ana", "cy"}) || !n.Ring {
		t.Errorf("told %+v", n)
	}
	want(t, "only its note", put(bo, train, map[string]any{"day": 1, "title": "Train", "starts": "23:00", "place": "Gare de Lyon", "note": "Coach 7", "version": 2, "tell": true}), http.StatusNoContent)
	w.Told("only a note", "moved by bo, Train")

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
		want(t, what, ana.Do("POST", trip+"/events", bad.body, nil), http.StatusBadRequest, bad.code)
	}

	// What is in one trip isn't reached through another.
	other := w.trip(bo, "Bo's", days{})
	want(t, "through another trip", bo.Do("PUT", other+"/events/"+train, map[string]any{"title": "Mine", "version": 3}, nil), http.StatusNotFound)
	want(t, "deleted through another trip", bo.Do("DELETE", other+"/events/"+train, nil, nil), http.StatusNotFound)
	want(t, "voted through another trip", bo.Do("PUT", other+"/events/"+train+"/vote", nil, nil), http.StatusNotFound)
	want(t, "deleted", bo.Do("DELETE", trip+"/events/"+train, nil, nil), http.StatusNoContent)
	w.Told("deleted")
	want(t, "cy changes their mind", cy.Do("DELETE", trip+"/events/"+swim+"/vote", nil, nil), http.StatusNoContent)
	if p := read(t, ana, trip); titles(p, 1) != "Gîte, Swim, Dinner" || len(p.Events[1].Votes) != 0 {
		t.Errorf("in the end = %+v", p.Events)
	}
}

// To-dos have a person and a day; whoever has one ticks it off, even a viewer, and hears of it the day before, once.
func TestJourneyTodos(t *testing.T) {
	w := newTestApp(t)
	c := w.friends("ana", "bo", "cy")
	ana, bo, cy := c[0], c[1], c[2]
	trip := w.trip(ana, "Belledonne", days{"2027-06-11", "2027-06-13", "Europe/Paris"})
	w.in(ana, trip, "cy", spaces.Viewer)

	want(t, "for someone not in it", ana.Do("POST", trip+"/todos", map[string]any{"text": "x", "person": "bo"}, nil), http.StatusBadRequest, "not_member")
	want(t, "by no day", ana.Do("POST", trip+"/todos", map[string]any{"text": "x", "due": "soon"}, nil), http.StatusBadRequest, "invalid_due")
	hut := add(t, ana, trip+"/todos", map[string]any{"text": "Book the hut"})
	bus := add(t, ana, trip+"/todos", map[string]any{"text": "Check the bus", "person": "cy", "due": "2027-06-10"})
	want(t, "bo's, not in it", bo.Do("PUT", trip+"/todos/"+hut+"/done", map[string]any{"done": true}, nil), http.StatusNotFound)
	want(t, "someone else's", cy.Do("PUT", trip+"/todos/"+hut+"/done", map[string]any{"done": true}, nil), http.StatusForbidden, "forbidden_role")

	at := func(s string, told ...string) {
		t.Helper()
		w.clock.set(t, s)
		if err := w.remind(t.Context()); err != nil {
			t.Fatal(err)
		}
		w.Told(s, told...)
	}
	at("2027-06-09T06:59:00Z") // 8:59 in Paris
	at("2027-06-09T07:00:00Z", "todo_due by , Check the bus")
	if n := w.Notices()[0]; n.Thing != bus || n.SpaceID != idOf(trip) || !slices.Equal(n.To, []string{"cy"}) {
		t.Errorf("told %+v", n)
	}
	at("2027-06-09T18:00:00Z", "todo_due by , Check the bus")
	want(t, "a day later", ana.Do("PUT", trip+"/todos/"+bus, map[string]any{"text": "Check the bus", "person": "cy", "due": "2027-06-11", "version": 1}, nil), http.StatusNoContent)
	w.Told("another day")
	want(t, "over a newer version", ana.Do("PUT", trip+"/todos/"+bus, map[string]any{"text": "x", "version": 1}, nil), http.StatusConflict, "changed_since")
	want(t, "cy did it", cy.Do("PUT", trip+"/todos/"+bus+"/done", map[string]any{"done": true}, nil), http.StatusNoContent)
	w.Told("done")
	at("2027-06-10T09:00:00Z", "starts by , Belledonne")
	if n := w.Notices()[0]; n.Thing != idOf(trip) || !slices.Equal(n.To, []string{"ana", "cy"}) {
		t.Errorf("told %+v", n)
	}
	at("2027-06-10T10:00:00Z", "starts by , Belledonne")

	p := read(t, ana, trip)
	if len(p.Todos) != 2 || p.Todos[0].ID != hut || !p.Todos[1].Done || p.Todos[1].Version != 2 {
		t.Errorf("todos = %+v", p.Todos)
	}
	// Someone who left has no to-do; it is there for someone else.
	w.out(trip, "cy")
	if p := read(t, ana, trip); p.Todos[1].Person != "" {
		t.Errorf("cy's to-do = %+v", p.Todos[1])
	}
	want(t, "deleted", ana.Do("DELETE", trip+"/todos/"+hut, nil, nil), http.StatusNoContent)
	want(t, "deleted again", ana.Do("DELETE", trip+"/todos/"+hut, nil, nil), http.StatusNotFound)
}

// The friends choose the dates in a poll: each says yes, maybe or no to each, and those who don't are nudged once a day. The
// dates picked are said, for the screens to change the group's at kipitid.
func TestJourneyPolls(t *testing.T) {
	w := newTestApp(t)
	c := w.friends("ana", "bo", "cy")
	ana, bo, cy := c[0], c[1], c[2]
	trip := w.trip(ana, "Belledonne", days{})
	w.in(ana, trip, "bo", spaces.Editor)
	w.in(ana, trip, "cy", spaces.Viewer)
	add(t, ana, trip+"/events", map[string]any{"day": 2, "title": "Hike"})

	may, june := map[string]string{"starts": "2027-05-28", "ends": "2027-05-30"}, map[string]string{"starts": "2027-06-11", "ends": "2027-06-13"}
	ask := map[string]any{"question": "Which weekend?", "dates": []any{may, june}}
	want(t, "cy asks", cy.Do("POST", trip+"/polls", ask, nil), http.StatusForbidden, "forbidden_role")
	for what, dates := range map[string][]any{"one": {may}, "twice the same": {may, may}, "backwards": {may, map[string]string{"starts": "2027-06-13", "ends": "2027-06-11"}},
		"eleven": slices.Repeat([]any{may}, 11)} {
		want(t, what, ana.Do("POST", trip+"/polls", map[string]any{"question": "Which?", "dates": dates}, nil), http.StatusBadRequest, "invalid_poll_dates")
	}
	id := add(t, ana, trip+"/polls", ask)
	poll := trip + "/polls/" + id
	options := read(t, cy, trip).Polls[0].Options
	answer := func(c *client, a map[string]string) backendtest.Response { return c.Do("PUT", poll+"/answers", a, nil) }
	want(t, "ana answers", answer(ana, map[string]string{options[0].ID: "no", options[1].ID: "yes"}), http.StatusNoContent)
	want(t, "cy answers one", answer(cy, map[string]string{options[1].ID: "maybe"}), http.StatusNoContent)
	want(t, "cy changes it", answer(cy, map[string]string{options[1].ID: "yes"}), http.StatusNoContent)
	want(t, "no answer", answer(cy, map[string]string{options[1].ID: "perhaps"}), http.StatusBadRequest, "invalid_answer")
	want(t, "no option", answer(cy, map[string]string{"nope": "yes"}), http.StatusNotFound)

	want(t, "cy nudges", cy.Do("POST", poll+"/nudge", nil, nil), http.StatusForbidden, "forbidden_role")
	want(t, "ana nudges", ana.Do("POST", poll+"/nudge", nil, nil), http.StatusNoContent)
	want(t, "ana nudges again", ana.Do("POST", poll+"/nudge", nil, nil), http.StatusTooManyRequests, "nudged_already")
	w.clock.set(t, time.Now().Add(25*time.Hour).Format(time.RFC3339))
	want(t, "ana nudges the day after", ana.Do("POST", poll+"/nudge", nil, nil), http.StatusNoContent)

	want(t, "cy chooses", cy.Do("POST", poll+"/close", map[string]string{"choice": options[1].ID}, nil), http.StatusForbidden, "forbidden_role")
	want(t, "a date of no poll", bo.Do("POST", poll+"/close", map[string]string{"choice": "nope"}, nil), http.StatusBadRequest, "invalid_choice")
	want(t, "bo chooses", bo.Do("POST", poll+"/close", map[string]string{"choice": options[1].ID}, nil), http.StatusNoContent)
	want(t, "an answer too late", answer(bo, map[string]string{options[0].ID: "yes"}), http.StatusConflict, "poll_closed")
	p := read(t, ana, trip)
	if !p.Polls[0].Closed || p.Polls[0].Chosen != options[1].ID || titles(p, 2) != "Hike" || p.Polls[0].Options[1].Answers["cy"] != domain.Yes {
		t.Errorf("chosen = %+v", p)
	}

	// A poll of choices: the one picked is said.
	hut := map[string]any{"question": "Which hut?", "choices": []string{"Refuge du Merle", " Camp by the lake "}}
	want(t, "cy asks for choices", cy.Do("POST", trip+"/polls", hut, nil), http.StatusForbidden, "forbidden_role")
	for what, choices := range map[string][]string{"one": {"A"}, "twice the same": {"A", " A"}, "an empty one": {"A", " "}, "a long one": {"A", strings.Repeat("b", 121)},
		"eleven": strings.Split("abcdefghijk", "")} {
		want(t, what, ana.Do("POST", trip+"/polls", map[string]any{"question": "Which?", "choices": choices}, nil), http.StatusBadRequest, "invalid_poll_choices")
	}
	want(t, "both", ana.Do("POST", trip+"/polls", map[string]any{"question": "Which?", "dates": []any{may, june}, "choices": []string{"A", "B"}}, nil), http.StatusBadRequest, "invalid_poll_choices")
	hutID := add(t, bo, trip+"/polls", hut)
	which := read(t, cy, trip).Polls[0]
	if which.Dates || len(which.Options) != 2 || which.Options[0].Text != "Refuge du Merle" || which.Options[1].Text != "Camp by the lake" {
		t.Fatalf("choices = %+v", which)
	}
	merle, camp := which.Options[0].ID, which.Options[1].ID
	want(t, "maybe a hut", cy.Do("PUT", trip+"/polls/"+hutID+"/answers", map[string]string{merle: "maybe"}, nil), http.StatusBadRequest, "invalid_answer")
	want(t, "a hut", cy.Do("PUT", trip+"/polls/"+hutID+"/answers", map[string]string{merle: "yes", camp: "no"}, nil), http.StatusNoContent)
	want(t, "choose it", bo.Do("POST", trip+"/polls/"+hutID+"/close", map[string]string{"choice": merle}, nil), http.StatusNoContent)
	if p := read(t, ana, trip); !p.Polls[0].Closed || p.Polls[0].Chosen != merle || p.Polls[0].Options[0].Answers["cy"] != domain.Yes {
		t.Errorf("hut chosen = %+v", p)
	}
	want(t, "hut deleted", bo.Do("DELETE", trip+"/polls/"+hutID, nil, nil), http.StatusNoContent)

	// A yes / no question.
	sunrise := trip + "/polls/" + add(t, bo, trip+"/polls", map[string]any{"question": "Up at 5:00?"})
	q := read(t, cy, trip).Polls[0]
	if q.Dates || len(q.Options) != 1 || q.By != "bo" {
		t.Fatalf("question = %+v", q)
	}
	want(t, "maybe", cy.Do("PUT", sunrise+"/answers", map[string]string{q.Options[0].ID: "maybe"}, nil), http.StatusBadRequest, "invalid_answer")
	want(t, "yes", cy.Do("PUT", sunrise+"/answers", map[string]string{q.Options[0].ID: "yes"}, nil), http.StatusNoContent)
	want(t, "a choice of none", ana.Do("POST", sunrise+"/close", map[string]string{"choice": q.Options[0].ID}, nil), http.StatusBadRequest, "invalid_choice")
	want(t, "closed", ana.Do("POST", sunrise+"/close", map[string]string{}, nil), http.StatusNoContent)
	want(t, "deleted", ana.Do("DELETE", sunrise, nil, nil), http.StatusNoContent)
	if p := read(t, ana, trip); len(p.Polls) != 1 {
		t.Errorf("polls = %+v", p.Polls)
	}
}

// A calendar app reads the person's trips behind a secret link, which they can change or take away.
func TestJourneyCalendar(t *testing.T) {
	w := newTestApp(t)
	c := w.friends("ana", "bo")
	ana, bo := c[0], c[1]
	trip := w.trip(ana, "Belledonne", days{"2027-06-11", "2027-06-13", "Europe/Paris"})
	add(t, ana, trip+"/events", map[string]any{"day": 1, "title": "Gîte, les Airelles", "starts": "22:30", "ends": "08:00", "place": "Le Rivier", "note": "Door code\nin the booking"})
	add(t, ana, trip+"/events", map[string]any{"title": "An idea"})
	w.trip(bo, "Bo's", days{"2027-06-11", "2027-06-11", ""})

	link := func(method string) string {
		t.Helper()
		var out struct{ Token string }
		want(t, method+" the link", ana.Do(method, "/api/me/calendar", nil, &out), http.StatusOK)
		if out.Token == "" {
			return ""
		}
		return "/api/public/calendar/" + out.Token + ".ics"
	}
	if got := link("GET"); got != "" {
		t.Errorf("a link nobody asked for: %s", got)
	}
	first := link("POST")
	anon := w.With("")
	r := anon.Do("GET", first, nil, nil)
	want(t, "the calendar", r, http.StatusOK)
	for _, line := range []string{"SUMMARY:Belledonne", "DTSTART;VALUE=DATE:20270611", "DTEND;VALUE=DATE:20270614", `SUMMARY:Gîte\, les Airelles`,
		"DTSTART:20270611T203000Z", "DTEND:20270612T060000Z", "LOCATION:Le Rivier", `DESCRIPTION:Door code\nin the booking`} {
		if !strings.Contains(r.String(), line+"\r\n") {
			t.Errorf("no %s in\n%s", line, r)
		}
	}
	if r.Header.Get("Content-Type") != "text/calendar; charset=utf-8" || strings.Contains(r.String(), "An idea") || strings.Contains(r.String(), "Bo's") {
		t.Errorf("%v\n%s", r.Header, r)
	}

	second := link("POST")
	want(t, "the link before", anon.Do("GET", first, nil, nil), http.StatusNotFound)
	want(t, "the new one", anon.Do("GET", second, nil, nil), http.StatusOK)
	w.SetUser(kipitid.User{Subject: "ana", Name: "Ana", Banned: true})
	w.Pull()
	want(t, "banned", anon.Do("GET", second, nil, nil), http.StatusNotFound)
	w.SetUser(kipitid.User{Subject: "ana", Name: "Ana"})
	w.Pull()
	want(t, "taken away", ana.Do("DELETE", "/api/me/calendar", nil, nil), http.StatusNoContent)
	want(t, "no more", anon.Do("GET", second, nil, nil), http.StatusNotFound)
}

// A trip made a moment ago at kipitid opens before the sync says it is there.
func TestTripJustMade(t *testing.T) {
	w := newTestApp(t)
	ana := w.friends("ana", "bo")[0]
	for _, page := range []string{"", "/card"} {
		var id string
		if err := w.ActOnSpaces(func(s *spaces.Service) (err error) {
			id, err = s.Create(t.Context(), ana.id, spaces.Space{Name: "Vercors", Kind: spaces.Trip})
			return err
		}); err != nil {
			t.Fatal(err)
		}
		if p := read(t, ana, "/api/groups/"+id+page); p.Name != "Vercors" {
			t.Errorf("read %s %+v", page, p)
		}
	}
}
