package domain

import (
	"strings"
	"testing"
)

// A day keeps its order: what has no time stays where it was put, what has one is in time's order in the places left.
func TestArrange(t *testing.T) {
	ev := func(s string) Event { // "id" or "id@09:00"
		id, at, _ := strings.Cut(s, "@")
		return Event{ID: id, Starts: at}
	}
	to := func(s string) *string { return &s }
	for name, tt := range map[string]struct {
		day    string
		e      string
		before *string
		want   string
	}{
		"the first":            {"", "a", nil, "a"},
		"new, last":            {"a b", "c", nil, "a b c"},
		"before another":       {"a b", "c", to("b"), "a c b"},
		"last":                 {"a b c", "a", to(""), "b c a"},
		"before one now gone":  {"a b", "c", to("gone"), "a b c"},
		"left where it is":     {"a b c", "b", nil, "a b c"},
		"a time between":       {"x a@09:00 y b@14:00", "c@10:00", nil, "x a@09:00 y c@10:00 b@14:00"},
		"dragged out of time":  {"a@09:00 b@14:00", "b@14:00", to("a"), "a@09:00 b@14:00"},
		"its time changed":     {"a@09:00 y b@14:00", "a@20:00", nil, "b@14:00 y a@20:00"},
		"at the same time":     {"a@09:00 b@09:00", "c@09:00", nil, "a@09:00 b@09:00 c@09:00"},
		"no time any more":     {"a@09:00 b@14:00", "b", nil, "a@09:00 b"},
		"untimed before timed": {"a@09:00 b@14:00", "y", to("b"), "a@09:00 y b@14:00"},
	} {
		var day []Event
		for _, s := range strings.Fields(tt.day) {
			day = append(day, ev(s))
		}
		var got []string
		for _, e := range Arrange(day, ev(tt.e), tt.before) {
			s := e.ID
			if e.Starts != "" {
				s += "@" + e.Starts
			}
			got = append(got, s)
		}
		if g := strings.Join(got, " "); g != tt.want {
			t.Errorf("%s: %s, want %s", name, g, tt.want)
		}
	}
}

func TestTripDates(t *testing.T) {
	trip := Trip{Starts: "2027-02-27", TimeZone: "Europe/Paris"}
	if trip.Date(3) != "2027-03-01" || (Trip{}).Date(1) != "" {
		t.Errorf("day 3 = %s, without dates %q", trip.Date(3), (Trip{}).Date(1))
	}
	if trip.Location().String() != "Europe/Paris" || (Trip{}).Location().String() != "UTC" {
		t.Error("time zones")
	}
}
