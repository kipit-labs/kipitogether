package domain

import (
	"context"
	"io"
)

// MaxFileBytes is the most a file added to the papers weighs, kipitdocs's own limit.
const MaxFileBytes = 50 << 20

// ErrPaper is a file kipitdocs refused.
var ErrPaper = Coded(ErrInvalid, "paper_refused", "a ticket is a PDF, JPEG or PNG file of 50 MB at most")

// Papers are a trip's in kipitdocs: asked for as the person, never kept here.
type Papers struct {
	// URL is their page there; a paper's is URL/documents/<id>.
	URL string `json:"url"`
	// CanAdd is whether the person may add one from here.
	CanAdd    bool    `json:"canAdd"`
	Documents []Paper `json:"documents"`
	// More is whether there are others there.
	More bool `json:"more"`
}

// Paper is one, by its id there. Status is waiting until its text is read, then read or failed.
type Paper struct {
	ID     string `json:"id"`
	Title  string `json:"title"`
	Status string `json:"status"`
	// Text is what was read in it, only in one asked for by its id.
	Text string `json:"-"`
	// Kind is what it seems to be once it is read: receipt, ticket, or "" for anything else. Ticket and Receipt are what the
	// text says read as each, whatever the kind: a person may say it is the other.
	Kind    string   `json:"kind,omitempty"`
	Ticket  *Ticket  `json:"ticket,omitempty"`
	Receipt *Receipt `json:"receipt,omitempty"`
}

// Receipt is what a receipt seems to say, each "" when not found: a person checks it.
type Receipt struct {
	Shop string `json:"shop"`
	// Date is YYYY-MM-DD, never one to come.
	Date string `json:"date"`
	// Total is in minor units of Currency, 0 for none. Currency is "" when nothing on it says.
	Total    int64  `json:"total"`
	Currency string `json:"currency"`
	// Unsure are the fields (date, total) that were a guess between several.
	Unsure []string `json:"unsure"`
}

// Ticket is what a ticket or a booking seems to say, each "" when not found: a person checks it.
type Ticket struct {
	// Kind is train, flight, bus, ferry, stay, or "" for anything else.
	Kind string `json:"kind"`
	// From and To are found together, for a journey.
	From  string `json:"from"`
	To    string `json:"to"`
	Place string `json:"place"`
	// Date is YYYY-MM-DD, Starts and Ends the clock there (09:00).
	Date   string `json:"date"`
	Starts string `json:"starts"`
	Ends   string `json:"ends"`
	// Price is in minor units of Currency, 0 for none.
	Price    int64  `json:"price"`
	Currency string `json:"currency"`
	// Unsure are the fields (date, starts, price) that were a guess between several.
	Unsure []string `json:"unsure"`
}

// PapersApp is kipitdocs, asked as a person about a space of kipitid's.
type PapersApp interface {
	// Papers is nil when there is nothing to show them: no kipitdocs here, or none they may use.
	Papers(ctx context.Context, as Asker, space string) (*Papers, error)
	// AddPaper and Paper are ErrNotFound when Papers would be nil. A file the space has already is that paper.
	AddPaper(ctx context.Context, as Asker, space, name string, file io.Reader) (Paper, error)
	Paper(ctx context.Context, as Asker, space, id string) (Paper, error)
}
