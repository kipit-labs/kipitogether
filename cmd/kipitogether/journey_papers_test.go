package main

// A trip's papers, asked of kipitdocs as the person: a server here answers as its /api/world/v1 does.

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	kipitid "github.com/kipit-labs/kipitid/client"
	"github.com/kipit-labs/kipitid/social/spaces"

	"github.com/kipit-labs/kipitogether/internal/domain"
)

// fakeDocs is kipitdocs, answering answer with status (200 for zero), and keeping what it was last asked.
type fakeDocs struct {
	*httptest.Server
	status int
	answer string
	asked  string
	pass   pass
	file   []byte
	part   string            // the Range it was last asked
	header map[string]string // of its answers
}

func newDocs(t *testing.T) *fakeDocs {
	f := &fakeDocs{}
	f.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api/world/v1/app" {
			_, _ = io.WriteString(w, `{"app":"kipitdocs"}`)
			return
		}
		f.asked, f.pass = r.Method+" "+r.URL.RequestURI(), passOf(r)
		f.file, _ = io.ReadAll(r.Body)
		f.part = r.Header.Get("Range")
		for k, v := range f.header {
			w.Header().Set(k, v)
		}
		if f.status != 0 {
			w.WriteHeader(f.status)
		}
		_, _ = io.WriteString(w, f.answer)
	}))
	t.Cleanup(f.Close)
	return f
}

func TestJourneyPapers(t *testing.T) {
	w, docs := connected(t), newDocs(t)
	w.k.Allow(kipitid.CallableApp{ID: "my-papers", Name: "Papers", URL: docs.URL, Write: true})
	w.friends("Ana", "Bo", "Cy")
	ana, bo, cy := w.from("sub-ana"), w.from("sub-bo"), w.from("sub-cy")
	trip := newTrip(t, ana, map[string]any{"name": "Vercors", "starts": "2027-06-11", "ends": "2027-06-13"})
	w.join(ana, trip, "bo", spaces.Viewer)
	there := "/api/world/v1/spaces/" + w.k.Spaces()[0].ID + "/documents"

	docs.answer = `{"space":"01DOCS","canAdd":true,"documents":[{"id":"01P","title":"Train","type":"pdf","date":"2027-06-01","status":"read"}],"more":true}`
	var list *domain.Papers
	want(t, "papers", bo.do("GET", trip+"/papers", nil, &list), http.StatusOK)
	if list == nil || list.URL != docs.URL+"/spaces/01DOCS" || !list.CanAdd || !list.More || len(list.Documents) != 1 || list.Documents[0].Title != "Train" {
		t.Fatalf("papers %+v", list)
	}
	if docs.asked != "GET "+there || docs.pass != (pass{Aud: "my-papers", Sub: "sub-bo"}) {
		t.Errorf("asked %q with %+v", docs.asked, docs.pass)
	}

	// The file goes through as it is.
	file := bytes.Repeat([]byte("%PDF"), 100_000)
	docs.status, docs.answer = http.StatusCreated, `{"id":"01P","title":"Train","status":"waiting"}`
	var p domain.Paper
	want(t, "add", ana.do("POST", trip+"/papers?name=mon+billet+%26+co.pdf", file, &p), http.StatusCreated)
	if p.ID != "01P" || p.Status != "waiting" || p.Ticket != nil {
		t.Errorf("added %+v", p)
	}
	if docs.asked != "POST "+there+"?name=mon+billet+%26+co.pdf" || docs.pass != (pass{Aud: "my-papers", Sub: "sub-ana", Write: true}) || !bytes.Equal(docs.file, file) {
		t.Errorf("added %q, %d bytes, with %+v", docs.asked, len(docs.file), docs.pass)
	}

	// Once it is read, what it says: a date of the trip counts before the others.
	text, _ := json.Marshal("Train 6241\nPrinted 1 May 2027, conditions of 2 July 2027\nDeparture: 08:12 Lyon\nArrival: 09:35 Grenoble\n12 June\nTotal: 24.50 EUR")
	docs.status, docs.answer = 0, `{"id":"01P","title":"Train","status":"read","text":`+string(text)+`}`
	want(t, "read", bo.do("GET", trip+"/papers/01P", nil, &p), http.StatusOK)
	if got := p.Ticket; got == nil || got.Kind != "train" || got.Date != "2027-06-12" || got.Starts != "08:12" || got.Ends != "09:35" || got.From != "Lyon" ||
		got.To != "Grenoble" || got.Price != 2450 || got.Currency != "EUR" || len(got.Unsure) != 0 {
		t.Errorf("read %+v", got)
	}
	if p.Kind != "ticket" {
		t.Errorf("a %q", p.Kind)
	}
	docs.answer = `{"id":"01P","title":"Scan","status":"read","text":"Auberge du Lac\n12/06/2026 21:14\nTVA 10% 7,41\nTOTAL TTC 81,50 €\nCarte bancaire 81,50"}`
	want(t, "read a receipt", bo.do("GET", trip+"/papers/01P", nil, &p), http.StatusOK)
	if got := p.Receipt; p.Kind != "receipt" || got == nil || got.Shop != "Auberge du Lac" || got.Date != "2026-06-12" || got.Total != 8150 || got.Currency != "EUR" {
		t.Errorf("read a %q, %+v", p.Kind, got)
	}
	if docs.asked != "GET "+there+"/01P" {
		t.Errorf("asked %q", docs.asked)
	}

	// Refused here, before anything is asked.
	docs.asked = ""
	want(t, "a viewer adds", bo.do("POST", trip+"/papers", file, nil), http.StatusForbidden, "forbidden_role")
	want(t, "not in it", cy.do("GET", trip+"/papers", nil, nil), http.StatusNotFound, "not_found")
	want(t, "not in it, reads", cy.do("GET", trip+"/papers/01P", nil, nil), http.StatusNotFound, "not_found")
	want(t, "not in it, adds", cy.do("POST", trip+"/papers", file, nil), http.StatusNotFound, "not_found")
	if docs.asked != "" {
		t.Errorf("asked %q all the same", docs.asked)
	}

	for _, c := range []struct {
		status int
		add    int
		code   string
	}{
		{http.StatusBadRequest, http.StatusBadRequest, "paper_refused"},
		{http.StatusNotFound, http.StatusNotFound, "not_found"},
		{http.StatusForbidden, http.StatusForbidden, "forbidden_role"},
		{http.StatusBadGateway, http.StatusServiceUnavailable, "app_away"},
	} {
		docs.status = c.status
		want(t, http.StatusText(c.status), ana.do("POST", trip+"/papers", file, nil), c.add, c.code)
	}
	list = nil
	docs.status = http.StatusNotFound
	want(t, "no such space there", ana.do("GET", trip+"/papers", nil, &list), http.StatusOK)
	if list != nil {
		t.Errorf("no such space there: %+v", list)
	}
	// Last: docs may still be reading it once it is refused.
	want(t, "too big", ana.do("POST", trip+"/papers", make([]byte, domain.MaxFileBytes+1), nil), http.StatusBadRequest, "paper_refused")
}

// An event keeps the ticket it was made from, through a change that says nothing of it.
func TestJourneyEventPaper(t *testing.T) {
	app := newTestApp(t)
	c := app.setUp(t)
	trip := newTrip(t, c, map[string]any{"name": "Vercors"})
	const paper = "01JDZ0000000000000000000ZV"
	paperOf := func() string {
		var p domain.Plan
		want(t, "plan", c.do("GET", trip, nil, &p), http.StatusOK)
		return p.Events[0].Paper
	}
	var made struct{ ID string }
	want(t, "add", c.do("POST", trip+"/events", map[string]any{"title": "Train", "day": 1, "paper": paper}, &made), http.StatusCreated)
	if got := paperOf(); got != paper {
		t.Errorf("added with %q", got)
	}
	want(t, "change", c.do("PUT", trip+"/events/"+made.ID, map[string]any{"title": "The train", "day": 1, "version": 1}, nil), http.StatusNoContent)
	if got := paperOf(); got != paper {
		t.Errorf("changed to %q", got)
	}
	want(t, "not an id", c.do("POST", trip+"/events", map[string]any{"title": "Train", "day": 1, "paper": "../x"}, nil), http.StatusBadRequest, "invalid")

	alone := newTrip(t, c, map[string]any{"name": "Alone"})
	var list *domain.Papers
	want(t, "no kipitdocs", c.do("GET", alone+"/papers", nil, &list), http.StatusOK)
	want(t, "no kipitdocs, add", c.do("POST", alone+"/papers", []byte("x"), nil), http.StatusNotFound, "not_found")
	if list != nil {
		t.Errorf("no kipitdocs: %+v", list)
	}
}
