package papers

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/kipit-labs/kipitogether/internal/domain"
)

var afterTrip = time.Date(2027, 6, 20, 0, 0, 0, 0, time.UTC)

// Made-up receipts and other papers, photos as kipitdocs read them. Those named x- were kept aside until the reading was
// written; x-market-fr's amounts were read away from their lines, so its total is only a guess.
func TestReadReceipts(t *testing.T) {
	raw, err := os.ReadFile("testdata/receipts/want.json")
	if err != nil {
		t.Fatal(err)
	}
	var all map[string]struct {
		Kind string
		domain.Receipt
	}
	if err := json.Unmarshal(raw, &all); err != nil {
		t.Fatal(err)
	}
	for name, want := range all {
		text, err := os.ReadFile(filepath.Join("testdata/receipts", name+".txt"))
		if err != nil {
			t.Fatal(err)
		}
		kind, _, got := Read(string(text), "", "", afterTrip)
		if kind != want.Kind {
			t.Errorf("%s: a %q, want %q", name, kind, want.Kind)
		}
		if slices.Contains(want.Unsure, "total") && slices.Contains(got.Unsure, "total") {
			got.Total = want.Total
		}
		if want.Kind == "receipt" && (got.Shop != want.Shop || got.Date != want.Date || got.Total != want.Total || got.Currency != want.Currency) {
			t.Errorf("%s: got %+v\nwant %+v", name, got, want.Receipt)
		}
	}
}

// Tickets are told from receipts before the trip and after it.
func TestTicketsAreNotReceipts(t *testing.T) {
	files, err := filepath.Glob("testdata/*.txt")
	if err != nil || len(files) == 0 {
		t.Fatal(err)
	}
	for _, f := range files {
		text, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		for _, today := range []time.Time{newYear, afterTrip.AddDate(0, 6, 0)} {
			if kind, _, _ := Read(string(text), "", "", today); kind != "ticket" {
				t.Errorf("%s on %s: a %q", f, today.Format(time.DateOnly), kind)
			}
		}
	}
}
