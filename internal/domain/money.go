package domain

import "context"

// The trip's money is kipitspend's: asked for as the person, never kept here.
var (
	// ErrSignInAgain is kipitid not vouching for the person any more: the session they signed in here from is over there,
	// or they didn't sign in with it.
	ErrSignInAgain = Coded(ErrConflict, "kipitid_session_over", "sign in with kipitid again to use the other apps from here")
	// ErrAppAway is an app that doesn't answer.
	ErrAppAway = Coded(ErrUnavailable, "app_away", "the app isn't answering: try again shortly")
	// ErrExpense is an expense kipitspend refused.
	ErrExpense = Coded(ErrInvalid, "expense_refused", "kipitspend refused this expense: check the amount and the date")
)

// Away is ErrAppAway naming the app, for the page to say.
func Away(app string) error {
	return &Error{Kind: ErrAppAway.Kind, Code: ErrAppAway.Code, Msg: ErrAppAway.Msg, Params: map[string]any{"app": app}}
}

// Asker is who another app is asked as: a person here, and the kipitid session they signed in from ("" for none).
type Asker struct{ User, SID string }

// Money is a trip's in kipitspend. Amounts are in minor units of Currency; Budget is 0 for none.
type Money struct {
	// URL is its page there.
	URL      string `json:"url"`
	Currency string `json:"currency"`
	Budget   int64  `json:"budget"`
	Spent    int64  `json:"spent"`
	// CanAdd is whether the person may add an expense from here.
	CanAdd     bool            `json:"canAdd"`
	Members    []MoneyMember   `json:"members"`
	Categories []MoneyCategory `json:"categories"`
}

// MoneyMember is someone in the money, by their id there, with what they are owed: below zero, what they owe.
type MoneyMember struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	Me      bool   `json:"me,omitempty"`
	Balance int64  `json:"balance"`
}

// MoneyCategory is what an expense is for; Spent is 0 for all of them from a kipitspend that doesn't say (before 0.23).
type MoneyCategory struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Spent int64  `json:"spent"`
}

// Expense is one for everyone in the trip, paid by the member PaidBy. Key is a ULID: sent again with it, the expense is
// added once.
type Expense struct {
	Date       string `json:"date"`
	Amount     int64  `json:"amount"`
	CategoryID string `json:"categoryId"`
	Note       string `json:"note"`
	PaidBy     string `json:"paidBy"`
	Key        string `json:"key"`
}

// MoneyApp is kipitspend, asked as a person about a space of kipitid's.
type MoneyApp interface {
	// Money is nil when there is nothing to show them: no kipitspend here, or none they may use.
	Money(ctx context.Context, as Asker, space string) (*Money, error)
	// AddExpense is ErrNotFound when Money would be nil.
	AddExpense(ctx context.Context, as Asker, space string, e Expense) error
}
