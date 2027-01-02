package main

import (
	"net/http"
	"strings"
	"sync"
	"testing"
)

type access int

const (
	public access = iota // a guest's, or a calendar's: behind a secret of its own
	member               // anyone in kipitworld
	// A route of a trip: anyone in it may call it, with this role at least.
	viewer
	editor
	owner
)

// routeAccess is every route and who may call it. kipit's other apps may ask the public ones alone.
var routeAccess = map[string]access{
	"GET /api/me/calendar":                         member,
	"POST /api/me/calendar":                        member,
	"DELETE /api/me/calendar":                      member,
	"GET /api/public/calendar/{token}":             public,
	"GET /api/groups/{group}":                      viewer,
	"PATCH /api/groups/{group}":                    editor,
	"POST /api/groups/{group}/again":               editor,
	"GET /api/groups/{group}/card":                 viewer,
	"GET /api/groups/{group}/hikes/{id}/card":      viewer,
	"GET /api/groups/{group}/polls/{id}/card":      viewer,
	"POST /api/groups/{group}/papers/read":         viewer,
	"GET /api/groups/{group}/photo-clocks":         viewer,
	"PUT /api/groups/{group}/photo-clocks/{id}":    owner,
	"POST /api/groups/{group}/events":              editor,
	"PUT /api/groups/{group}/events/{id}":          editor,
	"DELETE /api/groups/{group}/events/{id}":       editor,
	"PUT /api/groups/{group}/events/{id}/vote":     viewer,
	"DELETE /api/groups/{group}/events/{id}/vote":  viewer,
	"POST /api/groups/{group}/hikes":               editor,
	"GET /api/groups/{group}/events/{id}/hike":     viewer,
	"PUT /api/groups/{group}/events/{id}/hike":     viewer,
	"GET /api/groups/{group}/events/{id}/hike.gpx": viewer,
	"GET /api/groups/{group}/walks":                viewer,
	"GET /api/groups/{group}/walks/{id}":           viewer,
	"PUT /api/groups/{group}/walks/{id}":           editor,
	"DELETE /api/groups/{group}/walks/{id}":        viewer,
	"POST /api/groups/{group}/todos":               editor,
	"PUT /api/groups/{group}/todos/{id}":           editor,
	"PUT /api/groups/{group}/todos/{id}/done":      editor,
	"DELETE /api/groups/{group}/todos/{id}":        editor,
	"POST /api/groups/{group}/packing":             editor,
	"DELETE /api/groups/{group}/packing/{id}":      editor,
	"PUT /api/groups/{group}/packing/{id}/person":  editor,
	"PUT /api/groups/{group}/packing/{id}/mine":    viewer,
	"PUT /api/groups/{group}/packing/{id}/packed":  viewer,
	"POST /api/groups/{group}/polls":               editor,
	"PUT /api/groups/{group}/polls/{id}/answers":   viewer,
	"POST /api/groups/{group}/polls/{id}/close":    editor,
	"POST /api/groups/{group}/polls/{id}/nudge":    editor,
	"DELETE /api/groups/{group}/polls/{id}":        editor,
	"POST /api/groups/{group}/guests":              owner,
	"POST /api/groups/{group}/guests/{id}/link":    owner,
	"DELETE /api/groups/{group}/guests/{id}":       owner,
	"GET /api/public/guest":                        public,
	"PUT /api/public/guest/events/{id}/vote":       public,
	"DELETE /api/public/guest/events/{id}/vote":    public,
	"PUT /api/public/guest/todos/{id}/done":        public,
	"PUT /api/public/guest/packing/{id}/mine":      public,
	"PUT /api/public/guest/packing/{id}/packed":    public,
	"PUT /api/public/guest/polls/{id}/answers":     public,
}

// at is a route's method and path, in the group, its other ids made up.
func at(route, group string) (method, path string) {
	method, path, _ = strings.Cut(route, " ")
	return method, strings.NewReplacer("{group}", group, "{id}", "01JDZ0000000000000000000ZZ", "{token}", "nope").Replace(path)
}

// Without a pass only public routes answer, and they want their own secret; another app's is none.
func TestRoutesNeedAPass(t *testing.T) {
	app := newTestApp(t)
	ana := app.friends("ana")[0]
	for route, who := range routeAccess {
		method, path := at(route, "ana")
		for what, r := range map[string]interface{ Code() string }{"nobody": app.With("").Do(method, path, "{}", nil), "another app": app.App("ana", true).Do(method, path, "{}", nil)} {
			if got := r.Code() == "signed_out"; got != (who != public) {
				t.Errorf("%s, %s: %s", route, what, r)
			}
			if who == public && r.Code() != "guest_link_over" && r.Code() != "not_found" {
				t.Errorf("%s without its secret, %s: %s", route, what, r)
			}
		}
		if r := ana.Do(method, path, "{}", nil); r.Code() == "signed_out" {
			t.Errorf("%s in kipitworld: %s", route, r)
		}
	}
	want(t, "no such route", ana.Do("GET", "/api/nothing", nil, nil), http.StatusNotFound, "not_found")
}

// A trip is its people's alone: every route of it answers 404 to someone else, as of one that isn't there.
func TestTripRoutesRefuseOthers(t *testing.T) {
	app := newTestApp(t)
	c := app.friends("ana", "dan")
	trip := idOf(app.trip(c[0], "Vercors", days{}))
	var asked sync.WaitGroup // at once: each waits for kipitid to say there is no such group
	for route := range routeAccess {
		if !strings.Contains(route, "{group}") {
			continue
		}
		for _, theirs := range []string{trip, "nope"} {
			asked.Go(func() {
				method, path := at(route, theirs)
				body := `{"timeZone":"UTC","hike":{"id":"h","name":"x"},"id":"h","name":"x"}`
				if strings.HasSuffix(route, "/answers") {
					body = "{}"
				}
				if r := c[1].Do(method, path, body, nil); r.Status != http.StatusNotFound || r.Code() != "not_found" {
					t.Errorf("%s of %s: %d %s", route, theirs, r.Status, r)
				}
			})
		}
	}
	asked.Wait()
}

// In a trip, each route asks its role first: a viewer reads and answers, an editor plans, an owner says who comes.
func TestTripRoutesByRole(t *testing.T) {
	app := newTestApp(t)
	c := app.friends("ana", "bo", "cy")
	trip := idOf(app.trip(c[0], "Vercors", days{}, "bo:viewer", "cy"))
	for route, who := range routeAccess {
		if !strings.Contains(route, "{group}") {
			continue
		}
		method, path := at(route, trip)
		for _, as := range []struct {
			*client
			refused bool
		}{{c[1], who == editor || who == owner}, {c[2], who == owner}} {
			r := as.Do(method, path, `{"timeZone":"UTC","hike":{"id":"h","name":"x"},"name":"x"}`, nil)
			what := route + " by " + as.id
			if as.refused {
				want(t, what, r, http.StatusForbidden, "forbidden_role")
			} else if r.Code() == "forbidden_role" {
				t.Errorf("%s: %d %s", what, r.Status, r)
			}
		}
	}
}
