package main

// kipitworld, the app that is every kipit app's screens: it asks kipitrip on its own routes, with a full pass.

import (
	"net/http"
	"testing"

	kipitid "github.com/kipit-labs/kipitid/client"
	"github.com/kipit-labs/kipitid/client/clienttest"
)

func (w *world) fullPass(subject string) *client {
	return w.with(w.k.FullPassFrom("kipitworld", &clienttest.User{Subject: subject, Email: subject + "@kipitrip.test", Name: subject}))
}

// Every route, with a full pass: kipitrip's own take it, but the admin's and those that take no session; how someone signs
// in doesn't. A route added shows here as one that takes it, or is refused on purpose.
func TestRoutesWithFullPass(t *testing.T) {
	w := connected(t)
	w.signIn("sub-ana", "Ana")
	ana := w.fullPass("sub-ana")
	for route, who := range routeAccess {
		if who == public || who == agent { // they look at no one, or at another credential
			continue
		}
		method, pattern := split(route)
		_, own := ownRoutes[route]
		t.Run(route, func(t *testing.T) {
			r := ana.do(method, path(pattern), "{}", nil)
			signedOut := r.status == http.StatusUnauthorized && r.code() == "signed_out"
			refused := r.status == http.StatusForbidden && r.code() == "no_pass" || !own && r.status == http.StatusNotFound // those of an app with email
			takes := own && who != admin || route == "GET /api/me" || route == "PATCH /api/me"
			if (signedOut || refused) == takes {
				t.Errorf("a full pass: %d %s", r.status, r)
			}
		})
	}
}

// Someone who never opened kipitrip is in it from kipitworld, as the account they have once they open it.
func TestJourneyFullPass(t *testing.T) {
	w := connected(t)
	w.k.SetUser(kipitid.User{Subject: "sub-ana", Name: "Ana"})
	w.pull()
	ana := w.fullPass("sub-ana")
	var me, same struct{ ID, Email string }
	want(t, "me", ana.do("GET", "/api/me", nil, &me), http.StatusOK)
	if me.Email != "sub-ana@kipitrip.test" {
		t.Errorf("me %+v", me)
	}
	want(t, "in kipitrip", w.signInFrom(&clienttest.User{Subject: "sub-ana"}).do("GET", "/api/me", nil, &same), http.StatusOK)
	if same.ID != me.ID {
		t.Errorf("two accounts: %+v, %+v", me, same)
	}

	w.k.SetUser(kipitid.User{Subject: "sub-ana", Name: "Ana", Banned: true})
	w.pull()
	if r := ana.do("GET", "/api/me", nil, nil); r.status != http.StatusForbidden {
		t.Errorf("banned: %d %s", r.status, r)
	}
}
