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
	var list []cards.Name
	want(t, "list", w.asking("sub-bo").do("GET", "/api/world/v1/trips", nil, &list), http.StatusOK)
	if len(list) != 1 || list[0] != (cards.Name{ID: id, Name: "Vercors", Starts: "2099-06-11", Ends: "2099-06-13"}) {
		t.Errorf("list %+v", list)
	}
	want(t, "ana's list", w.asking("sub-ana").do("GET", "/api/world/v1/trips", nil, &list), http.StatusOK)
	if len(list) != 1 {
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
