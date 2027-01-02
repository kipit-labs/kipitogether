package main

// The world the journeys of journey_leave_test.go take off kipitid.

import (
	"bytes"
	"database/sql"
	"log/slog"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"testing"

	kipitid "github.com/kipit-labs/kipitid/client"
	"github.com/kipit-labs/kipitid/client/clienttest"

	"github.com/kipit-labs/kipitrip/internal/config"
	"github.com/kipit-labs/kipitrip/internal/infrastructure/sqlite"
)

// kept are the tables of what people keep here.
var kept = []string{"trips", "trip_members", "events", "todos"}

// leaving is a world kipitrip was used in for a while: its own admin and Fay from before kipitid, Fay linked since;
// Ana, kipitid's admin, Bo and Oz, its other admin, who signed in from kipitid, Bo signed out everywhere since; Cy and
// Di, who never did; Eve, banned there.
type leaving struct {
	*world
	path string
	ids  map[string]string // by subject
}

func (l *leaving) asAdmin(subject string) *client {
	l.t.Helper()
	return l.signInFrom(&clienttest.User{Subject: subject, Groups: []string{"kipitrip:admin"}, AMR: []string{"pwd", "mfa"}})
}

// linkAt signs subject in at kipitid, where kipitrip asks for the password of their account, and links it. code
// passes the second factor of an account with one.
func (l *leaving) linkAt(subject, code string) *client {
	l.t.Helper()
	l.k.SignIn(&clienttest.User{Subject: subject, Email: subject + "@kipitrip.test", Name: subject})
	b := l.app.browser(l.t)
	if at := b.visit(kipitid.StartPath); at.String() != appURL+"/link-account" {
		l.t.Fatalf("%s landed on %s", subject, at)
	}
	linked := b.do("POST", kipitid.LinkPath, map[string]string{"password": password}, nil)
	if code == "" {
		want(l.t, "link "+subject, linked, http.StatusOK)
		return b
	}
	want(l.t, "link "+subject, linked, http.StatusAccepted)
	want(l.t, "their second factor", b.do("POST", "/api/auth/mfa", map[string]string{"code": code}, nil), http.StatusOK)
	return b
}

func newLeaving(t *testing.T) *leaving {
	t.Helper()
	alone := newTestApp(t)
	admin := alone.setUp(t)
	alone.join(t, admin, "sub-fay@kipitrip.test", "Fay")

	k := clienttest.NewKipitid(t, "kipitrip", oidcSecret)
	l := &leaving{path: alone.path, ids: map[string]string{}}
	l.world = connectTo(t, k, alone.restarted(t, withOIDC(k.Provider, false)))
	people := map[string]string{"sub-ana": "Ana", "sub-bo": "Bo", "sub-oz": "Oz", "sub-cy": "Cy", "sub-di": "Di", "sub-eve": "Eve", "sub-fay": "Fay"}
	for subject, name := range people {
		k.SetUser(kipitid.User{Subject: subject, Name: name})
	}
	l.pull()
	for subject := range people {
		u, err := l.bySubject(subject)
		if err != nil {
			t.Fatal(err)
		}
		l.ids[subject] = u.ID
	}
	ana, bo := l.asAdmin("sub-ana"), l.signInFrom(&clienttest.User{Subject: "sub-bo"})
	eve := l.signInFrom(&clienttest.User{Subject: "sub-eve"})
	l.asAdmin("sub-oz")
	l.linkAt("sub-fay", "")
	l.ids["sub-fay"] = l.idOf("sub-fay") // the account she had, not the person the sync made
	for _, c := range []*client{ana, bo, eve} {
		l.fill(c)
	}
	k.SetUser(kipitid.User{Subject: "sub-eve", Name: "Eve", Banned: true})
	k.SignOutEverywhere("sub-bo")
	l.pull()
	return l
}

// fill is what c keeps: a trip with an event and a to-do.
func (l *leaving) fill(c *client) {
	l.t.Helper()
	trip := newTrip(l.t, c, map[string]any{"name": "Vercors", "starts": "2027-06-11", "ends": "2027-06-13"})
	add(l.t, c, trip+"/events", map[string]any{"day": 1, "title": "Train", "starts": "17:10"})
	add(l.t, c, trip+"/todos", map[string]any{"text": "Book the hut"})
}

// reads is all c is shown of their trips.
func (l *leaving) reads(c *client) map[string]string {
	l.t.Helper()
	out := map[string]string{}
	var list []struct{ ID string }
	r := c.do("GET", "/api/trips", nil, &list)
	want(l.t, "trips", r, http.StatusOK)
	out["trips"] = r.String()
	for _, trip := range list {
		r := c.do("GET", "/api/trips/"+trip.ID, nil, nil)
		want(l.t, "trip", r, http.StatusOK)
		out[trip.ID] = avatars.ReplaceAllString(r.String(), "") // kipitid's, gone with it
	}
	return out
}

var avatars = regexp.MustCompile(`,"avatarId":"[^"]*"`)

var atKipitid = regexp.MustCompile(`,"kipitid":"[^"]*"`)

func same(t *testing.T, who string, before, after map[string]string) {
	t.Helper()
	for p, was := range before {
		was = atKipitid.ReplaceAllString(was, "") // the spaces are the app's own now
		if after[p] != was {
			t.Errorf("%s reads %s\n%s\nwas\n%s", who, p, after[p], was)
		}
	}
}

// leave is the command, run beside the app on its own connection, with kipitid's address in the settings.
func (l *leaving) leave(email, issuer string) (string, error) {
	l.t.Helper()
	st, err := sqlite.Open(l.t.Context(), l.path)
	if err != nil {
		l.t.Fatal(err)
	}
	defer func() { _ = st.Close() }()
	var out bytes.Buffer
	err = leaveKipitid(l.t.Context(), config.Config{AppURL: appURL, OIDCIssuer: issuer}, st, email, &out, slog.New(slog.DiscardHandler))
	return out.String(), err
}

func (l *leaving) exec(query string) {
	l.t.Helper()
	db, err := sql.Open("sqlite", l.path)
	if err != nil {
		l.t.Fatal(err)
	}
	defer func() { _ = db.Close() }()
	if _, err := db.ExecContext(l.t.Context(), query); err != nil {
		l.t.Fatal(err)
	}
}

// choose opens link (or what the command printed) and sets the password, with an email for someone who has none.
func choose(t *testing.T, app *testApp, link, email string) *client {
	t.Helper()
	_, fragment, _ := strings.Cut(link, "/reset-password#")
	fragment, _, _ = strings.Cut(fragment, "\n")
	q, err := url.ParseQuery(fragment)
	if err != nil || q.Get("token") == "" || (q.Get("email") != "") != (email != "") {
		t.Fatalf("the link in %q: %v", link, err)
	}
	c := app.client(t)
	want(t, "choose a password", c.do("POST", "/api/auth/password/reset", map[string]string{"token": q.Get("token"), "password": password, "email": email}, nil),
		http.StatusOK)
	return c
}
