package main

// What is shown of a trip where people talk about it, and what its papers say.

import (
	"net/http"
	"testing"

	"github.com/kipit-labs/kipitrip/internal/domain"
	"github.com/kipit-labs/kipitrip/internal/usecase/cards"
)

func TestJourneyCards(t *testing.T) {
	w := newTestApp(t)
	c := w.friends("ana", "bo", "cy")
	ana, bo, cy := c[0], c[1], c[2]
	trip := w.trip(ana, "Vercors", days{"2099-06-11", "2099-06-13", ""}, "bo:viewer")
	add(t, ana, trip+"/events", map[string]any{"day": 1, "title": "Train", "starts": "07:42"})
	event := add(t, ana, trip+"/hikes", map[string]any{"hike": planned("Grand Veymont"), "day": 2})

	var card cards.Trip
	want(t, "card", bo.Do("GET", trip+"/card", nil, &card), http.StatusOK)
	if card.ID != idOf(trip) || card.Name.Name != "Vercors" || len(card.Members) != 2 || card.Members[0] != (domain.Person{ID: "ana", Name: "Ana"}) ||
		card.Next == nil || *card.Next != (cards.Next{Title: "Train", Date: "2099-06-11", Starts: "07:42"}) ||
		len(card.Hikes) != 1 || card.Hikes[0].ID != event || card.Hikes[0].Date != "2099-06-12" {
		t.Errorf("card %+v", card)
	}
	hike := trip + "/hikes/" + event + "/card"
	var h cards.Hike
	want(t, "hike", bo.Do("GET", hike, nil, &h), http.StatusOK)
	if h.Name != "Grand Veymont" || h.DistanceM != 14200 || h.ElevationGainM != 1050 || h.Trip.Name != "Vercors" || len(h.Outline) != 2 || h.Outline[0][0] != [2]float64{5.5, 44.8} {
		t.Errorf("hike %+v", h)
	}
	want(t, "no such hike", bo.Do("GET", trip+"/hikes/nope/card", nil, nil), http.StatusNotFound, "not_found")
	for _, path := range []string{trip + "/card", hike} {
		want(t, "not in it", cy.Do("GET", path, nil, nil), http.StatusNotFound, "not_found")
		want(t, "another app", w.App("ana", true).Do("GET", path, nil, nil), http.StatusUnauthorized, "signed_out")
	}
}

// Bo and Ana answer a poll of theirs from the chat.
func TestJourneyPollCards(t *testing.T) {
	w := newTestApp(t)
	c := w.friends("ana", "bo", "cy")
	ana, bo, cy := c[0], c[1], c[2]
	trip := w.trip(ana, "Vercors", days{}, "bo:viewer")
	poll := add(t, ana, trip+"/polls", map[string]any{"question": "When?", "dates": []map[string]string{
		{"starts": "2099-06-11", "ends": "2099-06-13"}, {"starts": "2099-06-18", "ends": "2099-06-20"}}})
	hut := add(t, ana, trip+"/polls", map[string]any{"question": "Which hut?", "choices": []string{"A", "B"}})
	path := trip + "/polls/" + poll

	var card cards.Trip
	want(t, "card", bo.Do("GET", trip+"/card", nil, &card), http.StatusOK)
	if len(card.Polls) != 2 || card.Polls[1] != (cards.PollName{ID: poll, Question: "When?"}) {
		t.Errorf("polls %+v", card.Polls)
	}
	read := func(c *client, path string) (p cards.Poll) {
		t.Helper()
		want(t, c.id+" reads", c.Do("GET", path+"/card", nil, &p), http.StatusOK)
		return p
	}
	p := read(bo, path)
	if p.Question != "When?" || p.Trip.Name != "Vercors" || !p.Dates || p.Closed || len(p.Options) != 2 || p.Options[1].Starts != "2099-06-18" ||
		len(p.Waiting) != 1 || p.Waiting[0] != "Ana" {
		t.Fatalf("poll %+v", p)
	}
	first, second := p.Options[0].ID, p.Options[1].ID
	want(t, "bo answers", bo.Do("PUT", path+"/answers", map[string]string{first: "yes", second: "maybe"}, nil), http.StatusNoContent)
	want(t, "ana answers one", ana.Do("PUT", path+"/answers", map[string]string{first: "no"}, nil), http.StatusNoContent)
	if p = read(ana, path); p.Options[0].Yes != 1 || p.Options[0].No != 1 || p.Options[0].Mine != "no" || p.Options[1].Maybe != 1 || p.Options[1].Mine != "" || len(p.Waiting) != 0 {
		t.Errorf("ana's %+v", p)
	}
	if p = read(bo, path); p.Options[0].Mine != "yes" || len(p.Waiting) != 1 {
		t.Errorf("bo's %+v", p)
	}
	if p = read(bo, trip+"/polls/"+hut); p.Dates || p.Options[1].Text != "B" {
		t.Errorf("one of choices %+v", p)
	}
	want(t, "no such poll", bo.Do("GET", trip+"/polls/nope/card", nil, nil), http.StatusNotFound, "not_found")
	want(t, "not in it", cy.Do("GET", path+"/card", nil, nil), http.StatusNotFound, "not_found")
	want(t, "not in it, answering", cy.Do("PUT", path+"/answers", map[string]string{first: "yes"}, nil), http.StatusNotFound, "not_found")

	want(t, "close", ana.Do("POST", path+"/close", map[string]string{"choice": first}, nil), http.StatusNoContent)
	if p = read(bo, path); !p.Closed || p.Chosen != first {
		t.Errorf("closed %+v", p)
	}
	want(t, "card after", bo.Do("GET", trip+"/card", nil, &card), http.StatusOK)
	if len(card.Polls) != 1 {
		t.Errorf("a closed poll to pick: %+v", card.Polls)
	}
}

// What the text of a paper says, with the trip's days to tell which year it means.
func TestJourneyPaperRead(t *testing.T) {
	w := newTestApp(t)
	c := w.friends("ana", "bo")
	ana, bo := c[0], c[1]
	trip := w.trip(ana, "Vercors", days{"2027-06-11", "2027-06-13", ""})
	body := map[string]string{"text": "Billet de train\nParis Gare de Lyon → Grenoble\nDépart le 11/06/2027 à 17:10\nArrivée 20:13\nVoiture 7 place 42"}
	var r domain.Reading
	want(t, "read", ana.Do("POST", trip+"/papers/read", body, &r), http.StatusOK)
	if r.Kind != "ticket" || r.Ticket.Kind != "train" || r.Ticket.Date != "2027-06-11" || r.Ticket.Starts != "17:10" {
		t.Errorf("read %+v", r)
	}
	want(t, "not in it", bo.Do("POST", trip+"/papers/read", body, nil), http.StatusNotFound, "not_found")
}
