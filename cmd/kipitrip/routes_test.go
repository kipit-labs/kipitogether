package main

import (
	"context"
	"net/http"
	"strings"
	"testing"

	"github.com/kipit-labs/kipitid/accounts"
	"github.com/kipit-labs/kipitid/accounts/accountshttp"
	"github.com/kipit-labs/kipitid/accounts/smtp/smtptest"
	"github.com/kipit-labs/kipitid/client/clienttest"
	"github.com/kipit-labs/kipitid/social/socialhttp"

	"github.com/kipit-labs/kipitrip/internal/config"
	"github.com/kipit-labs/kipitrip/internal/domain"
)

type access int

const (
	public access = iota
	member        // any signed-in user
	admin
	// agent is a route for another app's pass: a session is no way in.
	agent
)

// routeAccess is every API route and who may call it: kipitrip's own, and the accounts module's as accountshttp
// declares them (public, or under /api/admin for admins, else members).
var routeAccess = func() map[string]access {
	m := map[string]access{}
	for _, route := range accountsRoutes() {
		_, path := split(route)
		switch {
		case accountshttp.Public(route):
			m[route] = public
		case strings.HasPrefix(path, "/api/admin/"):
			m[route] = admin
		default:
			m[route] = member
		}
	}
	for route, who := range ownRoutes {
		m[route] = who
	}
	return m
}()

// accountsRoutes are the accounts module's routes as kipitrip mounts them connected to a provider: no outside
// providers, its home provider's link step.
func accountsRoutes() []string {
	return accountshttp.Options[domain.User]{ProvidersOff: true, Home: noHome{},
		UpdateMe: func(context.Context, domain.User, func(any) error) (domain.User, error) { return domain.User{}, nil }}.Routes()
}

type noHome struct{}

func (noHome) Pending(*http.Request) (accounts.Identity, bool) { return accounts.Identity{}, false }
func (noHome) Claim(*http.Request) (accounts.Identity, func(bool), bool) {
	return accounts.Identity{}, nil, false
}
func (noHome) Drop(http.ResponseWriter, *http.Request) {}

func (noHome) SignOutURL(context.Context, string) (string, error) { return "", nil }

// ownRoutes are kipitrip's own API routes and who may call them.
var ownRoutes = map[string]access{
	"GET /api/health":                                   public,
	"GET /api/auth/oidc/start":                          public,
	"GET /api/auth/oidc/callback":                       public,
	"POST /api/kipitid/poke":                            public,
	"GET /api/social/people/{id}/picture":               member,
	"GET /api/social/people/{id}":                       member,
	"GET /api/social/connections":                       member,
	"PUT /api/social/friends/{id}":                      member,
	"DELETE /api/social/friends/{id}":                   member,
	"GET /api/social/blocks":                            member,
	"PUT /api/social/blocks/{id}":                       member,
	"DELETE /api/social/blocks/{id}":                    member,
	"GET /api/trips":                                    member,
	"POST /api/trips":                                   member,
	"GET /api/trips/{trip}":                             member,
	"PATCH /api/trips/{trip}":                           member,
	"DELETE /api/trips/{trip}":                          member,
	"PUT /api/trips/{trip}/members/{user}":              member,
	"DELETE /api/trips/{trip}/members/{user}":           member,
	"POST /api/trips/{trip}/events":                     member,
	"PUT /api/trips/{trip}/events/{id}":                 member,
	"DELETE /api/trips/{trip}/events/{id}":              member,
	"PUT /api/trips/{trip}/events/{id}/vote":            member,
	"DELETE /api/trips/{trip}/events/{id}/vote":         member,
	"POST /api/trips/{trip}/todos":                      member,
	"PUT /api/trips/{trip}/todos/{id}":                  member,
	"PUT /api/trips/{trip}/todos/{id}/done":             member,
	"DELETE /api/trips/{trip}/todos/{id}":               member,
	"POST /api/trips/{trip}/packing":                    member,
	"DELETE /api/trips/{trip}/packing/{id}":             member,
	"PUT /api/trips/{trip}/packing/{id}/person":         member,
	"PUT /api/trips/{trip}/packing/{id}/mine":           member,
	"PUT /api/trips/{trip}/packing/{id}/packed":         member,
	"POST /api/trips/{trip}/polls":                      member,
	"PUT /api/trips/{trip}/polls/{id}/answers":          member,
	"POST /api/trips/{trip}/polls/{id}/close":           member,
	"POST /api/trips/{trip}/polls/{id}/nudge":           member,
	"DELETE /api/trips/{trip}/polls/{id}":               member,
	"POST /api/trips/{trip}/again":                      member,
	"GET /api/trips/{trip}/money":                       member,
	"POST /api/trips/{trip}/expenses":                   member,
	"GET /api/trips/{trip}/hikes":                       member,
	"POST /api/trips/{trip}/hikes":                      member,
	"GET /api/trips/{trip}/events/{id}/hike":            member,
	"GET /api/trips/{trip}/events/{id}/hike.gpx":        member,
	"GET /api/trips/{trip}/papers":                      member,
	"POST /api/trips/{trip}/papers":                     member,
	"GET /api/trips/{trip}/papers/{id}":                 member,
	"GET /api/trips/{trip}/photos":                      member,
	"POST /api/trips/{trip}/photos":                     member,
	"POST /api/trips/{trip}/papers/{id}/photo":          member,
	"GET /api/trips/{trip}/photos/{id}/file":            member,
	"GET /api/trips/{trip}/photos/{id}/thumb":           member,
	"PUT /api/trips/{trip}/photos/{id}/like":            member,
	"DELETE /api/trips/{trip}/photos/{id}/like":         member,
	"PUT /api/trips/{trip}/photo-clocks/{kipitid}":      member,
	"GET /api/trips/{trip}/walks":                       member,
	"GET /api/trips/{trip}/my-walks":                    member,
	"GET /api/trips/{trip}/walks/{id}":                  member,
	"PUT /api/trips/{trip}/walks/{id}":                  member,
	"DELETE /api/trips/{trip}/walks/{id}":               member,
	"DELETE /api/trips/{trip}/photos/{id}":              member,
	"POST /api/trips/{trip}/videos":                     member,
	"PATCH /api/trips/{trip}/videos/{id}":               member,
	"PUT /api/trips/{trip}/videos/{id}/thumb":           member,
	"DELETE /api/trips/{trip}/videos/{id}":              member,
	"POST /api/trips/{trip}/guests":                     member,
	"POST /api/trips/{trip}/guests/{id}/link":           member,
	"DELETE /api/trips/{trip}/guests/{id}":              member,
	"GET /api/guest":                                    public,
	"PUT /api/guest/events/{id}/vote":                   public,
	"DELETE /api/guest/events/{id}/vote":                public,
	"PUT /api/guest/todos/{id}/done":                    public,
	"PUT /api/guest/packing/{id}/mine":                  public,
	"PUT /api/guest/packing/{id}/packed":                public,
	"PUT /api/guest/polls/{id}/answers":                 public,
	"GET /api/push":                                     member,
	"PUT /api/push/subscription":                        member,
	"DELETE /api/push/subscription":                     member,
	"GET /api/me/calendar":                              member,
	"POST /api/me/calendar":                             member,
	"DELETE /api/me/calendar":                           member,
	"GET /api/calendar/{token}":                         public,
	"GET /api/world/v1/app":                             public,
	"GET /api/world/v1/trips":                           agent,
	"GET /api/world/v1/trips/{trip}":                    agent,
	"GET /api/world/v1/trips/{trip}/hikes/{id}":         agent,
	"GET /api/world/v1/trips/{trip}/polls/{id}":         agent,
	"PUT /api/world/v1/trips/{trip}/polls/{id}/answers": agent,
}

// The social module's routes are all listed, so one it adds can't go unchecked.
func TestSocialRoutesListed(t *testing.T) {
	for _, route := range socialhttp.Routes {
		if _, ok := ownRoutes[route]; !ok {
			t.Errorf("ownRoutes lacks %s", route)
		}
	}
}

// split is a route's method and path.
func split(route string) (method, path string) {
	method, path, _ = strings.Cut(route, " ")
	return method, path
}

func path(pattern string) string {
	return strings.NewReplacer("{id}", "01JDZ0000000000000000000ZZ", "{sid}", "01JDZ0000000000000000000ZX", "{group}", "admin",
		"{user}", "01JDZ0000000000000000000ZY", "{trip}", "01JDZ0000000000000000000ZW", "{token}", "nosuchtoken", "{code}", "NOSUCHCODE").Replace(pattern)
}

// Signed out, only public routes answer; members are refused admin routes. Connected to kipitid and
// sending email, so their routes are there too.
func TestRoutesRefuseWhoMayNotCallThem(t *testing.T) {
	srv := smtptest.NewServer(t)
	app := newTestAppWith(t, func(c *config.Config) {
		withOIDC(clienttest.NewKipitid(t, "kipitrip", oidcSecret).Provider, false)(c)
		c.SMTPHost, c.SMTPPort, c.SMTPSecurity, c.SMTPFrom = "127.0.0.1", srv.Port, "none", "spend@kipitrip.test"
	})
	adm := app.setUp(t)
	mem := app.join(t, adm, "member@kipitrip.test", "Member")
	anon := app.client(t)
	for route, who := range routeAccess {
		method, pattern := split(route)
		if route == "POST /api/auth/logout" {
			continue // would end the session the other checks use
		}
		t.Run(route, func(t *testing.T) {
			r := anon.do(method, path(pattern), "{}", nil)
			signedOut := r.status == http.StatusUnauthorized && r.code() == "signed_out"
			if signedOut != (who != public) {
				t.Errorf("signed out: %d %s", r.status, r)
			}
			r = mem.do(method, path(pattern), "{}", nil)
			if refused := r.status == http.StatusForbidden && r.code() == "admin_only"; refused != (who == admin) {
				t.Errorf("member: %d %s", r.status, r)
			}
			if signedOut := r.status == http.StatusUnauthorized && r.code() == "signed_out"; signedOut != (who == agent) {
				t.Errorf("member signed out: %d %s", r.status, r)
			}
		})
	}
}

// A mutation from another site is refused before it reaches any route, even
// with a valid session; reads and the app itself are served with the
// security headers.
func TestCrossSiteAndHeaders(t *testing.T) {
	app := newTestApp(t)
	adm := app.setUp(t)
	req, _ := http.NewRequest("POST", app.url+"/api/admin/invites", strings.NewReader(`{"email":"x@kipitrip.test"}`))
	req.Header.Set("Origin", "https://evil.example")
	res, err := adm.http.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	_ = res.Body.Close()
	if res.StatusCode != http.StatusForbidden {
		t.Errorf("cross-site invite: %d", res.StatusCode)
	}
	var pending []any
	adm.do("GET", "/api/admin/invites", nil, &pending)
	if len(pending) != 0 {
		t.Errorf("cross-site invite created: %v", pending)
	}

	want(t, "unknown endpoint", adm.do("GET", "/api/nope", nil, nil), http.StatusNotFound, "not_found")
	for _, p := range []string{"/", "/settings", "/api/health"} {
		r := adm.do("GET", p, nil, nil)
		if r.status >= 300 || r.header.Get("X-Content-Type-Options") != "nosniff" || r.header.Get("Content-Security-Policy") == "" {
			t.Errorf("%s: %d %v", p, r.status, r.header)
		}
	}
}

// userID is the signed-in person's account id.
func userID(t *testing.T, c *client) string {
	t.Helper()
	var st struct{ User struct{ ID string } }
	want(t, "state", c.do("GET", "/api/auth/state", nil, &st), http.StatusOK)
	return st.User.ID
}
