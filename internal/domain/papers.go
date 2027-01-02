package domain

// Reading is what a paper seems to be and to say.
type Reading struct {
	// Kind is receipt, ticket, or "" for anything else. Ticket and Receipt are what the text says read as each, whatever the
	// kind: a person may say it is the other.
	Kind    string  `json:"kind"`
	Ticket  Ticket  `json:"ticket"`
	Receipt Receipt `json:"receipt"`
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
