package main

// What other kipit apps ask kipitogether as a person, with a pass from kipitid.

import (
	"net/http"
	"testing"

	kipitid "github.com/kipit-labs/kipitid/client"
	"github.com/kipit-labs/kipitid/client/clienttest"
	"github.com/kipit-labs/kipitid/social/spaces"

	"github.com/kipit-labs/kipitogether/internal/usecase/cards"
)

// bearer sends its token with every request.
type bearer string

func (b bearer) RoundTrip(r *http.Request) (*http.Response, error) {
	r.Header.Set("Authorization", "Bearer "+string(b))
	return http.DefaultTransport.RoundTrip(r)
}

func (w *world) with(token string) *client {
	c := w.app.client(w.t)
	c.http.Transport = bearer(token)
	return c
}

// asking is kipitchat asking as someone.
func (w *world) asking(subject string) *client {
	return w.with(w.k.PassFrom("kipitchat", subject, false))
}

func TestJourneyWorldCards(t *testing.T) {
	w, trek := connected(t), newTrek(t)
	w.k.Allow(kipitid.CallableApp{ID: "my-hikes", Name: "Hikes", URL: trek.URL})
	w.friends("Ana", "Bo", "Cy")
	ana := w.from("sub-ana")
	trip := newTrip(t, ana, map[string]any{"name": "Vercors", "starts": "2099-06-11", "ends": "2099-06-13"})
	w.join(ana, trip, "bo", spaces.Viewer)
	add(t, ana, trip+"/events", map[string]any{"day": 1, "title": "Train", "starts": "07:42"})
	event := add(t, ana, trip+"/hikes", map[string]any{"hike": "h1", "day": 2})
	old := newTrip(t, ana, map[string]any{"name": "Old"})
	want(t, "archive", ana.do("PATCH", old, map[string]any{"archived": true}, nil), http.StatusNoContent)
	id := trip[len("/api/trips/"):]
	card := "/api/world/v1/trips/" + id
	hike := card + "/hikes/" + event

	var which struct{ App string }
	want(t, "which app", w.app.client(t).do("GET", "/api/world/v1/app", nil, &which), http.StatusOK)
	if which.App != "kipitogether" {
		t.Errorf("app %q", which.App)
	}
	var list []cards.Listed
	want(t, "list", w.asking("sub-bo").do("GET", "/api/world/v1/trips", nil, &list), http.StatusOK)
	if len(list) != 1 || list[0] != (cards.Listed{Name: cards.Name{ID: id, Name: "Vercors", Starts: "2099-06-11", Ends: "2099-06-13"}, Space: w.k.Spaces()[0].ID}) {
		t.Errorf("list %+v", list)
	}
	want(t, "ana's list", w.asking("sub-ana").do("GET", "/api/world/v1/trips", nil, &list), http.StatusOK)
	if len(list) != 1 || !list[0].CanEdit {
		t.Errorf("with an archived one: %+v", list)
	}
	var c cards.Trip
	want(t, "card", w.asking("sub-bo").do("GET", card, nil, &c), http.StatusOK)
	if c.Name.Name != "Vercors" || len(c.Members) != 2 || c.Members[0] != (cards.Member{Name: "Ana", AvatarID: "sub-ana"}) ||
		c.Next == nil || *c.Next != (cards.Next{Title: "Train", Date: "2099-06-11", Starts: "07:42"}) ||
		len(c.Hikes) != 1 || c.Hikes[0].ID != event || c.Hikes[0].Date != "2099-06-12" {
		t.Errorf("card %+v", c)
	}
	var h cards.Hike
	want(t, "hike", w.asking("sub-bo").do("GET", hike, nil, &h), http.StatusOK)
	if h.Name != trek.name || h.DistanceM != 14200 || h.ElevationGainM != 1050 || h.Trip.Name != "Vercors" || len(h.Outline) != 2 || h.Outline[0][0] != [2]float64{5.5, 44.8} {
		t.Errorf("hike %+v", h)
	}
	want(t, "no such hike", w.asking("sub-bo").do("GET", card+"/hikes/nope", nil, nil), http.StatusNotFound, "not_found")

	// Nobody else, whatever they come with.
	for _, path := range []string{card, hike} {
		want(t, "not in it", w.asking("sub-cy").do("GET", path, nil, nil), http.StatusNotFound, "not_found")
		want(t, "a session", ana.do("GET", path, nil, nil), http.StatusUnauthorized, "signed_out")
		want(t, "no account", w.asking("sub-nobody").do("GET", path, nil, nil), http.StatusUnauthorized, "signed_out")
		want(t, "garbage", w.with("a.b.c").do("GET", path, nil, nil), http.StatusUnauthorized, "signed_out")
		other := clienttest.NewKipitid(t, "kipitogether", oidcSecret)
		want(t, "another kipitid's", w.with(other.PassFrom("kipitchat", "sub-ana", false)).do("GET", path, nil, nil), http.StatusUnauthorized, "signed_out")
	}
	want(t, "a pass elsewhere", w.asking("sub-ana").do("GET", trip, nil, nil), http.StatusUnauthorized, "signed_out")
	pass := w.k.PassFrom("kipitchat", "sub-bo", false)
	want(t, "bo out", ana.do("DELETE", trip+"/members/"+w.idOf("sub-bo"), nil, nil), http.StatusNoContent)
	want(t, "taken out", w.with(pass).do("GET", card, nil, nil), http.StatusNotFound, "not_found")
	w.k.SetUser(kipitid.User{Subject: "sub-ana", Name: "Ana", Banned: true})
	w.pull()
	want(t, "banned", w.asking("sub-ana").do("GET", card, nil, nil), http.StatusUnauthorized, "signed_out")
}

// Bo and Ana answer a poll of theirs from the chat: the answers are the app's own.
func TestJourneyWorldPolls(t *testing.T) {
	w := connected(t)
	w.friends("Ana", "Bo", "Cy")
	ana := w.from("sub-ana")
	trip := newTrip(t, ana, map[string]any{"name": "Vercors"})
	w.join(ana, trip, "bo", spaces.Viewer)
	poll := add(t, ana, trip+"/polls", map[string]any{"question": "When?", "dates": []map[string]string{
		{"starts": "2099-06-11", "ends": "2099-06-13"}, {"starts": "2099-06-18", "ends": "2099-06-20"}}})
	hut := add(t, ana, trip+"/polls", map[string]any{"question": "Which hut?", "choices": []string{"A", "B"}})
	card := "/api/world/v1/trips/" + trip[len("/api/trips/"):]
	path := card + "/polls/" + poll
	writing := func(who string) *client { return w.with(w.k.PassFrom("kipitchat", who, true)) }

	var c cards.Trip
	want(t, "card", w.asking("sub-bo").do("GET", card, nil, &c), http.StatusOK)
	if len(c.Polls) != 1 || c.Polls[0] != (cards.PollName{ID: poll, Question: "When?"}) {
		t.Errorf("polls %+v", c.Polls)
	}
	read := func(who string) (p cards.Poll) {
		t.Helper()
		want(t, who+" reads", w.asking(who).do("GET", path, nil, &p), http.StatusOK)
		return p
	}
	p := read("sub-bo")
	if p.Question != "When?" || p.Trip.Name != "Vercors" || !p.Dates || p.Closed || len(p.Options) != 2 || p.Options[1].Starts != "2099-06-18" ||
		len(p.Waiting) != 1 || p.Waiting[0] != "Ana" {
		t.Fatalf("poll %+v", p)
	}
	first, second := p.Options[0].ID, p.Options[1].ID
	want(t, "bo answers", writing("sub-bo").do("PUT", path+"/answers", map[string]string{first: "yes", second: "maybe"}, nil), http.StatusNoContent)
	want(t, "ana answers one", writing("sub-ana").do("PUT", path+"/answers", map[string]string{first: "no"}, nil), http.StatusNoContent)
	if p = read("sub-ana"); p.Options[0].Yes != 1 || p.Options[0].No != 1 || p.Options[0].Mine != "no" || p.Options[1].Maybe != 1 || p.Options[1].Mine != "" || len(p.Waiting) != 0 {
		t.Errorf("ana's %+v", p)
	}
	if p = read("sub-bo"); p.Options[0].Mine != "yes" || len(p.Waiting) != 1 {
		t.Errorf("bo's %+v", p)
	}
	yes := map[string]string{first: "yes"}
	want(t, "no such answer", writing("sub-bo").do("PUT", path+"/answers", map[string]string{first: "perhaps"}, nil), http.StatusBadRequest, "invalid_answer")
	want(t, "one of choices", w.asking("sub-bo").do("GET", card+"/polls/"+hut, nil, nil), http.StatusNotFound, "not_found")
	want(t, "no such poll", w.asking("sub-bo").do("GET", card+"/polls/nope", nil, nil), http.StatusNotFound, "not_found")

	// Only someone in it, from an app let change things.
	want(t, "to read only", w.asking("sub-bo").do("PUT", path+"/answers", yes, nil), http.StatusForbidden, "read_only_pass")
	want(t, "a session", ana.do("PUT", path+"/answers", yes, nil), http.StatusUnauthorized, "signed_out")
	want(t, "not in it", w.asking("sub-cy").do("GET", path, nil, nil), http.StatusNotFound, "not_found")
	want(t, "not in it, answering", writing("sub-cy").do("PUT", path+"/answers", yes, nil), http.StatusNotFound, "not_found")

	want(t, "close", ana.do("POST", trip+"/polls/"+poll+"/close", map[string]string{"choice": first}, nil), http.StatusNoContent)
	want(t, "closed", writing("sub-bo").do("PUT", path+"/answers", yes, nil), http.StatusConflict, "poll_closed")
	if p = read("sub-bo"); !p.Closed || p.Chosen != first {
		t.Errorf("closed %+v", p)
	}
	want(t, "card after", w.asking("sub-bo").do("GET", card, nil, &c), http.StatusOK)
	if len(c.Polls) != 0 {
		t.Errorf("a closed poll to pick: %+v", c.Polls)
	}
}
