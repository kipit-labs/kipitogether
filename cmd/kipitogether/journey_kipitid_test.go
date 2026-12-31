package main

// Connected to kipitid: its people, profiles, bans, sign-outs and deletions come from its sync. clienttest's fake
// kipitid stands in for it; the client module's own journey runs against kipitid itself.

import (
	"context"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/kipit-labs/kipitid/accounts"
	kipitid "github.com/kipit-labs/kipitid/client"
	"github.com/kipit-labs/kipitid/client/clienttest"

	"github.com/kipit-labs/kipitogether/internal/config"
	"github.com/kipit-labs/kipitogether/internal/domain"
)

type world struct {
	t   *testing.T
	k   *clienttest.Kipitid
	app *testApp
}

// connected serves the app signing in at a fake kipitid with an empty world.
func connected(t *testing.T) *world {
	t.Helper()
	k := clienttest.NewKipitid(t, "kipitogether", oidcSecret)
	return connectTo(t, k, newTestAppWith(t, withOIDC(k.Provider, false)))
}

func connectTo(t *testing.T, k *clienttest.Kipitid, app *testApp) *world {
	t.Helper()
	if app.sync == nil {
		t.Fatal("not connected")
	}
	k.PokeURL = app.url + kipitid.PokePath
	return &world{t: t, k: k, app: app}
}

// signIn makes someone of the world, who signs in to kipitogether in a new browser.
func (w *world) signIn(subject, name string) *client {
	w.t.Helper()
	w.k.SetUser(kipitid.User{Subject: subject, Name: name})
	return w.signInFrom(&clienttest.User{Subject: subject})
}

// signInFrom signs u in to kipitogether in a new browser, from their kipitid session u.SID ("" for one kipitid never
// named).
func (w *world) signInFrom(u *clienttest.User) *client {
	w.t.Helper()
	u.Email, u.Name = u.Subject+"@kipitogether.test", u.Subject
	w.k.SignIn(u)
	b := w.app.browser(w.t)
	if at := b.visit(kipitid.StartPath); at.String() != appURL+"/" {
		w.t.Fatalf("%s signed in to %s", u.Subject, at)
	}
	return b
}

// bySubject is the user kipitid's subject is here.
func (w *world) bySubject(subject string) (domain.User, error) {
	id, err := w.app.st.People(w.k.URL).UserID(context.Background(), subject)
	if err != nil {
		return domain.User{}, err
	}
	return w.app.st.GetUser(context.Background(), id)
}

func (w *world) idOf(subject string) string {
	w.t.Helper()
	u, err := w.bySubject(subject)
	if err != nil {
		w.t.Fatal(err)
	}
	return u.ID
}

// pull is kipitid poking the app, and the app done pulling.
func (w *world) pull() {
	w.t.Helper()
	if err := w.k.Poke(); err != nil {
		w.t.Fatal(err)
	}
	if err := w.app.sync(context.Background()); err != nil {
		w.t.Fatal(err)
	}
}

func me(t *testing.T, c *client) user {
	t.Helper()
	var u user
	want(t, "me", c.do("GET", "/api/me", nil, &u), http.StatusOK)
	return u
}

// The profile kipitid holds is edited on its account page and comes only from the sync: kipitogether refuses it.
func TestJourneyKipitidProfile(t *testing.T) {
	w := connected(t)
	ana := w.signIn("sub-ana", "Ana")
	w.signIn("sub-bo", "Bo")
	var st struct{ Account string }
	want(t, "state", ana.do("GET", "/api/auth/state", nil, &st), http.StatusOK)
	if st.Account != w.k.URL+"/account?from=kipitogether" {
		t.Errorf("account page = %q", st.Account)
	}
	for _, field := range []map[string]any{{"name": "Ana B"}, {"language": "fr"}} {
		want(t, "profile here", ana.do("PATCH", "/api/me", field, nil), http.StatusForbidden, "profile_at_provider")
	}
	w.k.SetUser(kipitid.User{Subject: "sub-ana", Name: "Ana C", Language: "fr"})
	w.pull()
	if got := me(t, ana); got.Name != "Ana C" || got.Language != "fr" {
		t.Errorf("after kipitid's change: %+v", got)
	}
}

// An avatar is drawn from the person's id at kipitid, for those synced before kipitogether kept it too: a restart fills it
// in. An account of kipitogether's own has none, nor one of a provider that isn't kipitid.
func TestJourneyKipitidAvatar(t *testing.T) {
	alone := newTestApp(t)
	admin := alone.setUp(t)
	bo := alone.join(t, admin, "bo@kipitogether.test", "Bo")
	k := clienttest.NewKipitid(t, "kipitogether", oidcSecret)
	if _, err := alone.st.LinkIdentity(t.Context(), accounts.ExternalIdentity{UserID: me(t, bo).ID, Issuer: k.URL, Subject: "sub-bo"}); err != nil {
		t.Fatal(err)
	}
	w := connectTo(t, k, alone.restarted(t, withOIDC(k.Provider, false)))
	if got := me(t, w.signIn("sub-ana", "Ana")); got.AvatarID != "sub-ana" {
		t.Errorf("ana, synced = %+v", got)
	}
	// Not in the fake kipitid's world: only the start can have filled it in.
	if u, err := w.bySubject("sub-bo"); err != nil || u.AvatarID != "sub-bo" {
		t.Errorf("bo, from before = %+v, %v", u, err)
	}
	if got := me(t, admin); got.AvatarID != "" {
		t.Errorf("the admin, not on kipitid = %+v", got)
	}

	idp := clienttest.New(t, "kipitogether", oidcSecret)
	app := newTestAppWith(t, withOIDC(idp, false))
	idp.SignIn(&clienttest.User{Subject: "cy@kipitogether.test", Email: "cy@kipitogether.test", Name: "Cy"})
	cy := app.browser(t)
	cy.visit(kipitid.StartPath)
	if got := me(t, cy); got.Name != "Cy" || got.AvatarID != "" {
		t.Errorf("cy, at another provider = %+v", got)
	}
}

// A sign-out everywhere ends the sessions made before it, a ban all of them; deleting someone at kipitid deletes them
// here, even when the app only learns it from a snapshot.
func TestJourneyKipitidSignOutsAndDeletion(t *testing.T) {
	w := connected(t)
	ana, bo := w.signIn("sub-ana", "Ana"), w.signIn("sub-bo", "Bo")
	w.pull()

	w.k.SignOutEverywhere("sub-ana")
	w.pull()
	want(t, "ana, signed out everywhere", ana.do("GET", "/api/me", nil, nil), http.StatusUnauthorized, "signed_out")
	again := w.signInFrom(&clienttest.User{Subject: "sub-ana"})
	want(t, "ana, signed in since", again.do("GET", "/api/me", nil, nil), http.StatusOK)
	w.k.SetUser(kipitid.User{Subject: "sub-ana", Name: "Ana", Banned: true})
	w.pull()
	want(t, "ana, banned", again.do("GET", "/api/me", nil, nil), http.StatusUnauthorized, "signed_out")
	if u, err := w.bySubject("sub-ana"); err != nil || !u.KipitidBanned {
		t.Errorf("ana's ban = %+v, %v", u, err)
	}
	w.k.SetUser(kipitid.User{Subject: "sub-ana", Name: "Ana"})
	w.pull()
	want(t, "ana, ban lifted", w.signInFrom(&clienttest.User{Subject: "sub-ana"}).do("GET", "/api/me", nil, nil), http.StatusOK)

	// kipitid deletes Bo and is restored from a backup: the app takes a snapshot, which names Bo deleted.
	w.k.DeleteUser("sub-bo")
	w.k.NewEpoch()
	w.pull()
	want(t, "bo, deleted", bo.do("GET", "/api/me", nil, nil), http.StatusUnauthorized, "signed_out")
	if _, err := w.bySubject("sub-bo"); err == nil {
		t.Error("bo is still here")
	}
	if _, err := w.bySubject("sub-ana"); err != nil {
		t.Errorf("ana: %v", err)
	}
}

// Signing out of one kipitid session (one browser, or another app there) ends only the sessions signed in from it,
// and those from before kipitogether kept which: the others stay.
func TestJourneyKipitidSignOutOneSession(t *testing.T) {
	w := connected(t)
	w.k.SetUser(kipitid.User{Subject: "sub-ana", Name: "Ana"})
	before := time.Now().Add(-time.Hour)
	phone := w.signInFrom(&clienttest.User{Subject: "sub-ana", SID: "sid-phone", AuthTime: before})
	laptop := w.signInFrom(&clienttest.User{Subject: "sub-ana", SID: "sid-laptop", AuthTime: before})
	older := w.signInFrom(&clienttest.User{Subject: "sub-ana", AuthTime: before})

	w.k.SignOut("sub-ana", "sid-phone")
	w.pull()
	want(t, "the phone", phone.do("GET", "/api/me", nil, nil), http.StatusUnauthorized, "signed_out")
	want(t, "a session with no sid", older.do("GET", "/api/me", nil, nil), http.StatusUnauthorized, "signed_out")
	want(t, "the laptop", laptop.do("GET", "/api/me", nil, nil), http.StatusOK)
}

// Connected, deleting the account leaves kipitogether: the person stays, kipitid's, and comes back as the same one.
func TestJourneyKipitidLeave(t *testing.T) {
	w := connected(t)
	ana := w.signIn("sub-ana", "Ana")
	anaID := me(t, ana).ID
	want(t, "leave", ana.do("DELETE", "/api/me", map[string]string{"password": ""}, nil), http.StatusNoContent)
	want(t, "ana, gone", ana.do("GET", "/api/me", nil, nil), http.StatusUnauthorized, "signed_out")
	if u, err := w.bySubject("sub-ana"); err != nil || u.Email != "" {
		t.Errorf("ana, left = %+v, %v", u, err)
	}
	if got := me(t, w.signInFrom(&clienttest.User{Subject: "sub-ana"})); got.ID != anaID {
		t.Errorf("back as %+v", got)
	}
}

// An account made before kipitogether knew kipitid links on a sign-in there with its password, taking kipitid's profile;
// one held while kipitid signs the person out everywhere links nothing.
func TestJourneyKipitidLink(t *testing.T) {
	alone := newTestApp(t)
	admin := alone.setUp(t)
	cyID := me(t, alone.join(t, admin, "cy@kipitogether.test", "Cy")).ID
	k := clienttest.NewKipitid(t, "kipitogether", oidcSecret)
	k.SetUser(kipitid.User{Subject: "sub-cy", Name: "Cy K"})
	w := connectTo(t, k, alone.restarted(t, withOIDC(k.Provider, false)))
	w.pull()

	// at is when Cy signed in at kipitid; zero for kipitid not saying.
	held := func(at time.Time) *client {
		k.SignIn(&clienttest.User{Subject: "sub-cy", Email: "cy@kipitogether.test", Name: "Cy", AuthTime: at})
		b := w.app.browser(t)
		if at := b.visit(kipitid.StartPath); at.String() != appURL+"/link-account" {
			t.Fatalf("cy landed on %s", at)
		}
		return b
	}
	b := held(time.Now().Add(-time.Minute))
	k.SignOutEverywhere("sub-cy")
	w.pull()
	want(t, "link, signed out everywhere", b.do("POST", kipitid.LinkPath, map[string]string{"password": password}, nil),
		http.StatusUnauthorized, "sign_in_revoked")
	if ids, _ := w.app.st.ListIdentities(context.Background(), cyID); len(ids) != 0 {
		t.Errorf("cy linked anyway: %+v", ids)
	}

	b = held(time.Time{})
	var linked user
	want(t, "link", b.do("POST", kipitid.LinkPath, map[string]string{"password": password}, &linked), http.StatusOK)
	if linked.ID != cyID {
		t.Errorf("linked as %+v", linked)
	}
	if got := me(t, b); got.Name != "Cy K" {
		t.Errorf("cy, linked = %+v", got)
	}
}

// A database kipitid's sync wrote runs connected to kipitid only: without it, its bans and deletions would stop
// reaching kipitogether.
func TestKipitidDatabaseNeedsKipitid(t *testing.T) {
	w := connected(t)
	w.signIn("sub-ana", "Ana")
	w.pull()
	other := clienttest.New(t, "kipitogether", oidcSecret)
	for name, set := range map[string]func(*config.Config){"no provider": func(*config.Config) {}, "another provider": withOIDC(other, false)} {
		cfg := config.Config{SetupToken: setupToken, AppURL: appURL}
		set(&cfg)
		if _, err := wire(t.Context(), cfg, w.app.st, &fakePush{}, domain.SystemClock{}, quiet); err == nil || !strings.Contains(err.Error(), "kipitid") {
			t.Errorf("%s: %v", name, err)
		}
	}
}
