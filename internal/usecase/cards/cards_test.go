package cards

import (
	"testing"
	"time"

	"github.com/kipit-labs/kipitogether/internal/domain"
)

func TestNext(t *testing.T) {
	p := domain.Plan{Trip: domain.Trip{Starts: "2027-06-11", Ends: "2027-06-13", TimeZone: "Europe/Paris"}, Events: []domain.Event{
		{Title: "An idea"},
		{Day: 1, Title: "Train", Starts: "07:42"},
		{Day: 1, Title: "Shopping"},
		{Day: 2, Title: "Hike", Starts: "09:00"},
	}}
	for now, want := range map[string]string{
		"2027-05-30T12:00:00Z": "Train",
		"2027-06-11T05:42:00Z": "Train", // 07:42 there
		"2027-06-11T05:43:00Z": "Shopping",
		"2027-06-11T21:59:00Z": "Shopping",
		"2027-06-11T22:00:00Z": "Hike", // midnight there
		"2027-06-12T07:01:00Z": "",
	} {
		at, _ := time.Parse(time.RFC3339, now)
		got := ""
		if n := next(p, at); n != nil {
			got = n.Title
		}
		if got != want {
			t.Errorf("at %s: %q, want %q", now, got, want)
		}
	}
	p.Starts, p.Ends = "", ""
	if n := next(p, time.Now()); n != nil {
		t.Errorf("without dates: %+v", n)
	}
}

func TestOutline(t *testing.T) {
	long := make([][]float64, 5001)
	for i := range long {
		long[i] = []float64{5 + float64(i)/1e4, 44.123456789, 1000}
	}
	got := outline([][][]float64{long, {{1, 2}, {3, 4}}})
	if len(got) != 2 || len(got[0]) > outlinePoints+1 || got[0][0] != [2]float64{5, 44.12346} || got[0][len(got[0])-1][0] != 5.5 {
		t.Errorf("outline of %d points, from %v", len(got[0]), got[0][0])
	}
	if len(got[1]) != 2 || got[1][1] != [2]float64{3, 4} {
		t.Errorf("a short segment: %v", got[1])
	}
}
