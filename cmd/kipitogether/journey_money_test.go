package main

// A trip's money, asked of kipitspend as the person: a server here answers as its /api/world/v1 does.

import (
	"encoding/base64"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	kipitid "github.com/kipit-labs/kipitid/client"
	"github.com/kipit-labs/kipitid/client/clienttest"
	"github.com/kipit-labs/kipitid/social/spaces"

	"github.com/kipit-labs/kipitogether/internal/domain"
)

// fakeSpend is kipitspend, answering status (200 for zero), and keeping what it was last asked.
type fakeSpend struct {
	*httptest.Server
	status int
	slow   atomic.Bool // a call given up may still be on its way
	path   string
	pass   pass
	body   map[string]any
}

// pass is what the pass a request came with says.
type pass struct {
	Aud, Sub string
	Write    bool
}

func passOf(r *http.Request) (p pass) {
	_, claims, _ := strings.Cut(r.Header.Get("Authorization"), ".")
	claims, _, _ = strings.Cut(claims, ".")
	raw, _ := base64.RawURLEncoding.DecodeString(claims)
	_ = json.Unmarshal(raw, &p)
	return p
}

const spendMoney = `{"space":"01SPEND","currency":"EUR","budget":80000,"spent":38800,"canAdd":true,
	"members":[{"id":"m1","name":"Ana","me":true,"balance":1225},{"id":"m2","name":"Bo","balance":-1225}],"categories":[{"id":"c1","name":"Food"}]}`

func newSpend(t *testing.T) *fakeSpend {
	f := &fakeSpend{}
	f.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api/world/v1/app" {
			_, _ = io.WriteString(w, `{"app":"kipitspend"}`)
			return
		}
		if f.slow.Load() {
			<-r.Context().Done()
			return
		}
		f.path, f.body = r.Method+" "+r.URL.Path, nil
		f.pass = passOf(r)
		_ = json.NewDecoder(r.Body).Decode(&f.body)
		if f.status != 0 {
			w.WriteHeader(f.status)
			return
		}
		_, _ = io.WriteString(w, spendMoney)
	}))
	t.Cleanup(f.Close)
	return f
}

func (w *world) from(subject string) *client {
	return w.signInFrom(&clienttest.User{Subject: subject, SID: "sid-" + subject})
}

func TestJourneyMoney(t *testing.T) {
	w, spend := connected(t), newSpend(t)
	other := httptest.NewServer(http.NotFoundHandler()) // an app that doesn't say which it is
	t.Cleanup(other.Close)
	w.k.Allow(kipitid.CallableApp{ID: "docs", Name: "Docs", URL: other.URL, Write: true})
	w.k.Allow(kipitid.CallableApp{ID: "my-money", Name: "Money", URL: spend.URL, Write: true})
	w.friends("Ana", "Bo", "Cy")
	ana, bo, cy := w.from("sub-ana"), w.from("sub-bo"), w.from("sub-cy")
	trip := newTrip(t, ana, map[string]any{"name": "Vercors"})
	w.join(ana, trip, "bo", spaces.Viewer)
	space := w.k.Spaces()[0].ID

	var m *domain.Money
	want(t, "money", bo.do("GET", trip+"/money", nil, &m), http.StatusOK)
	if m == nil || m.URL != spend.URL+"/spaces/01SPEND" || m.Budget != 80000 || m.Spent != 38800 || !m.CanAdd || len(m.Members) != 2 || !m.Members[0].Me ||
		m.Members[1].Balance != -1225 || len(m.Categories) != 1 {
		t.Fatalf("money %+v", m)
	}
	if spend.path != "GET /api/world/v1/spaces/"+space+"/money" || spend.pass.Sub != "sub-bo" || spend.pass.Aud != "my-money" || spend.pass.Write {
		t.Errorf("asked %q with %+v", spend.path, spend.pass)
	}

	lunch := map[string]any{"date": "2027-06-12", "amount": 2450, "categoryId": "c1", "note": "Lunch", "paidBy": "m2", "key": "01JDZ0000000000000000000ZV"}
	want(t, "add", ana.do("POST", trip+"/expenses", lunch, nil), http.StatusNoContent)
	if spend.path != "POST /api/world/v1/spaces/"+space+"/expenses" || spend.pass.Sub != "sub-ana" || !spend.pass.Write ||
		spend.body["amount"] != 2450.0 || spend.body["paidBy"] != "m2" || spend.body["key"] != lunch["key"] {
		t.Errorf("added %q %+v with %+v", spend.path, spend.body, spend.pass)
	}

	// Refused here, before anything is asked.
	spend.path = ""
	want(t, "a viewer adds", bo.do("POST", trip+"/expenses", lunch, nil), http.StatusForbidden, "forbidden_role")
	want(t, "not in it", cy.do("GET", trip+"/money", nil, nil), http.StatusNotFound, "not_found")
	want(t, "not in it, adds", cy.do("POST", trip+"/expenses", lunch, nil), http.StatusNotFound, "not_found")
	if spend.path != "" {
		t.Errorf("asked %q all the same", spend.path)
	}

	// What kipitspend says no to.
	for _, c := range []struct {
		status   int
		money    int
		code     string
		add      int
		addCode  string
		describe string
	}{
		{http.StatusNotFound, http.StatusOK, "", http.StatusNotFound, "not_found", "no such space there"},
		{http.StatusUnauthorized, http.StatusOK, "", http.StatusNotFound, "not_found", "the pass refused"},
		{http.StatusBadRequest, http.StatusOK, "", http.StatusBadRequest, "expense_refused", "a bad expense"},
		{http.StatusForbidden, http.StatusForbidden, "forbidden_role", http.StatusForbidden, "forbidden_role", "their role there"},
		{http.StatusBadGateway, http.StatusServiceUnavailable, "app_away", http.StatusServiceUnavailable, "app_away", "down"},
	} {
		spend.status, m = c.status, nil
		want(t, c.describe, ana.do("GET", trip+"/money", nil, &m), c.money, c.code)
		if m != nil {
			t.Errorf("%s: %+v", c.describe, m)
		}
		want(t, c.describe+", add", ana.do("POST", trip+"/expenses", lunch, nil), c.add, c.addCode)
	}
	spend.status = 0
	spend.slow.Store(true)
	began := time.Now()
	want(t, "slow", ana.do("GET", trip+"/money", nil, nil), http.StatusServiceUnavailable, "app_away")
	if took := time.Since(began); took > 3*time.Second {
		t.Errorf("waited %s", took)
	}
	spend.slow.Store(false)

	// kipitid no longer vouches for them, or never did in this session.
	want(t, "signed in without a kipitid session", w.signInFrom(&clienttest.User{Subject: "sub-ana"}).do("GET", trip+"/money", nil, nil), http.StatusConflict, "kipitid_session_over")
	late := w.signInFrom(&clienttest.User{Subject: "sub-ana", SID: "sid-late"})
	w.k.SignOut("sub-ana", "sid-late") // not pulled yet: the session here still lives
	want(t, "their kipitid session over", late.do("GET", trip+"/money", nil, nil), http.StatusConflict, "kipitid_session_over")
}

// Without a kipitspend this app may use, or for a trip of its own, there is no money to show: nothing is wrong.
func TestJourneyNoMoney(t *testing.T) {
	none := func(what string, c *client, trip string) {
		t.Helper()
		if r := c.do("GET", trip+"/money", nil, nil); r.status != http.StatusOK || strings.TrimSpace(r.String()) != "null" {
			t.Errorf("%s: %d %s", what, r.status, r)
		}
		want(t, what+", add", c.do("POST", trip+"/expenses", map[string]any{"amount": 1}, nil), http.StatusNotFound, "not_found")
	}
	w := connected(t)
	w.friends("Ana")
	ana := w.from("sub-ana")
	none("no app", ana, newTrip(t, ana, map[string]any{"name": "Vercors"}))

	down := connected(t)
	down.k.Allow(kipitid.CallableApp{ID: "x", Name: "X", URL: "http://127.0.0.1:1"})
	down.friends("Ana")
	ana = down.from("sub-ana")
	none("an app down since the start", ana, newTrip(t, ana, map[string]any{"name": "Vercors"}))

	readOnly, spend := connected(t), newSpend(t)
	readOnly.k.Allow(kipitid.CallableApp{ID: "my-money", Name: "Money", URL: spend.URL})
	readOnly.friends("Ana")
	ana = readOnly.from("sub-ana")
	trip := newTrip(t, ana, map[string]any{"name": "Vercors"})
	var m *domain.Money
	want(t, "to see only", ana.do("GET", trip+"/money", nil, &m), http.StatusOK)
	if m == nil || m.CanAdd {
		t.Errorf("to see only: %+v", m)
	}
	want(t, "to see only, add", ana.do("POST", trip+"/expenses", map[string]any{"amount": 1}, nil), http.StatusNotFound, "not_found")

	alone := newTestApp(t)
	adm := alone.setUp(t)
	none("not connected", adm, newTrip(t, adm, map[string]any{"name": "Vercors"}))
}
