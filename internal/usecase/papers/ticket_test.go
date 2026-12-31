package papers

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/kipit-labs/kipitogether/internal/domain"
)

var newYear = time.Date(2027, 1, 1, 0, 0, 0, 0, time.UTC)

// Made-up tickets, PDFs and photos of paper, as kipitdocs read them. Those named x- were kept aside until the reading was
// written; x-train-fr2 has no price, its reader lost it.
func TestReadTickets(t *testing.T) {
	raw, err := os.ReadFile("testdata/want.json")
	if err != nil {
		t.Fatal(err)
	}
	var all map[string]domain.Ticket
	if err := json.Unmarshal(raw, &all); err != nil {
		t.Fatal(err)
	}
	for name, want := range all {
		text, err := os.ReadFile(filepath.Join("testdata", name+".txt"))
		if err != nil {
			t.Fatal(err)
		}
		got := ReadTicket(string(text), "", "", newYear)
		for _, f := range []struct {
			name string
			ok   bool
		}{
			{"date", got.Date == want.Date}, {"starts", got.Starts == want.Starts}, {"ends", got.Ends == want.Ends},
			{"from", got.From == want.From}, {"to", got.To == want.To}, {"place", strings.HasPrefix(got.Place, want.Place) && (want.Place != "" || got.Place == "")},
			{"price", got.Price == want.Price && (got.Currency == "EUR" || want.Price == 0)},
		} {
			if !f.ok {
				t.Errorf("%s: %s: got %+v\nwant %+v", name, f.name, got, want)
			}
		}
	}
}

func TestReadDates(t *testing.T) {
	for _, c := range []struct{ text, starts, ends, want, unsure string }{
		{"12 June 2027", "", "", "2027-06-12", ""},
		{"Le 1er août 2027", "", "", "2027-08-01", ""},
		{"August 1st, 2027", "", "", "2027-08-01", ""},
		{"12/06/27", "2027-06-11", "2027-06-13", "2027-06-12", ""},
		{"06/12/2027", "2027-06-11", "2027-06-13", "2027-06-12", ""}, // written the American way, as the trip says
		{"06/12/2027", "", "", "2027-12-06", "date"},                 // either way
		{"12 juin", "2028-06-11", "2028-06-13", "2028-06-12", ""},
		{"12 juin", "", "", "2027-06-12", "date"},
		{"2 janvier", "2027-12-30", "2028-01-03", "2028-01-02", ""},
		{"Seen 3 May 2027. Then 12 June 2027", "2027-06-11", "2027-06-13", "2027-06-12", ""},
		{"Booked on 3 May 2027", "", "", "2027-05-03", "date"}, // nothing better
		{"31/02/2027", "", "", "", ""},
		{"nothing", "", "", "", ""},
	} {
		got := ReadTicket(c.text, c.starts, c.ends, newYear)
		if got.Date != c.want || strings.Join(got.Unsure, " ") != c.unsure {
			t.Errorf("%q: %q, unsure %v", c.text, got.Date, got.Unsure)
		}
	}
}

func TestReadTimesAndPrices(t *testing.T) {
	for _, c := range []struct {
		text, starts, ends string
		price              int64
		currency, unsure   string
	}{
		{"Doors 7 PM, show 8:30 pm", "20:30", "", 0, "", ""},
		{"Doors 7 PM", "19:00", "", 0, "", ""},
		{"Tour 12:15 am", "00:15", "", 0, "", ""},
		{"Visite 14h - 16h30", "14:00", "16:30", 0, "", ""},
		{"Tour 10:00 or 14:00", "10:00", "", 0, "", "starts"},
		{"25:00 and 13 pm", "", "", 0, "", ""},
		{"2 x 30.00 EUR\nTotal 1 260,50 €", "", "", 126050, "EUR", ""},
		{"Total: £1,260", "", "", 126000, "GBP", ""},
		{"¥5,000", "", "", 5000, "JPY", ""},
		{"Adult €12, child €8", "", "", 1200, "EUR", "price"},
	} {
		got := ReadTicket(c.text, "", "", newYear)
		if got.Starts != c.starts || got.Ends != c.ends || got.Price != c.price || got.Currency != c.currency || strings.Join(got.Unsure, " ") != c.unsure {
			t.Errorf("%q: %+v", c.text, got)
		}
	}
}
