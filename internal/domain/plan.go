package domain

import (
	"context"
	"slices"
	"strings"
	"time"
)

// ErrChangedSince is a save over a version newer than the one it was made from: the page then shows the newer one.
var ErrChangedSince = Coded(ErrConflict, "changed_since", "someone changed it since you opened it")

// Event is something on a day of the trip, or an idea for one: Day 0.
type Event struct {
	ID    string `json:"id"`
	Day   int    `json:"day"`
	Title string `json:"title"`
	Note  string `json:"note"`
	Place string `json:"place"`
	// Starts and Ends are the clock on the wall (09:00) in the trip's time zone, "" for none. One that ends before it
	// starts ends the next day.
	Starts string `json:"starts"`
	Ends   string `json:"ends"`
	// Paper is the ticket it was made from, by its id in kipitdocs, "" for none.
	Paper string `json:"paper"`
	// Hike is the one it is, without its track, nil for none.
	Hike *Hike `json:"hike,omitempty"`
	// Votes are the members and guests who want it.
	Votes []string `json:"votes"`
	// Version grows with each save; one is saved over the version it was read at.
	Version int `json:"version"`
}

// Arrange is a day's events with e put before the event `before`, last for "" or one that isn't there, or left where it
// is for nil. Those with a time stay in its order, in the places those with a time had: the others don't move.
func Arrange(day []Event, e Event, before *string) []Event {
	at := func(id string) int { return slices.IndexFunc(day, func(o Event) bool { return o.ID == id }) }
	i := at(e.ID)
	day = slices.DeleteFunc(slices.Clone(day), func(o Event) bool { return o.ID == e.ID })
	if before != nil {
		i = at(*before)
	}
	if i < 0 {
		i = len(day)
	}
	day = slices.Insert(day, i, e)
	var timed []Event
	for _, o := range day {
		if o.Starts != "" {
			timed = append(timed, o)
		}
	}
	slices.SortStableFunc(timed, func(a, b Event) int { return strings.Compare(a.Starts, b.Starts) })
	for i := range day {
		if day[i].Starts != "" {
			day[i], timed = timed[0], timed[1:]
		}
	}
	return day
}

// Todo is something to do before or during the trip.
type Todo struct {
	ID   string `json:"id"`
	Text string `json:"text"`
	// Person is the member or guest who does it, "" for nobody yet.
	Person string `json:"person"`
	// Due is the day to do it by, YYYY-MM-DD, "" for none.
	Due     string `json:"due"`
	Done    bool   `json:"done"`
	Version int    `json:"version"`
}

// Answer is what someone says of a poll's option, "" for nothing yet.
type Answer string

const (
	Yes   Answer = "yes"
	Maybe Answer = "maybe"
	No    Answer = "no"
)

// Poll is a question to the members. With Dates each option is a range of days; with Choices, something said in a few
// words; else its only option is the question.
type Poll struct {
	ID       string   `json:"id"`
	Question string   `json:"question"`
	Dates    bool     `json:"dates"`
	By       string   `json:"by"`
	Options  []Option `json:"options"`
	Closed   bool     `json:"closed"`
	// Chosen is the option picked when a poll of dates or choices was closed, "" for none.
	Chosen   string     `json:"chosen"`
	NudgedAt *time.Time `json:"nudgedAt,omitempty"`
}

type Option struct {
	ID string `json:"id"`
	// Text is what it is in a poll of choices, "" in the others.
	Text   string `json:"text"`
	Starts string `json:"starts"`
	Ends   string `json:"ends"`
	// Answers are those of the members and guests who answered, by their id.
	Answers map[string]Answer `json:"answers"`
}

// Choices is whether its options are some to pick from: a yes to each that suits, a no to the others.
func (p Poll) Choices() bool { return len(p.Options) > 0 && p.Options[0].Text != "" }

// Missing are the members who left an option of the poll without an answer.
func (p Poll) Missing(members []Member) []Member {
	return slices.DeleteFunc(slices.Clone(members), func(m Member) bool {
		return !slices.ContainsFunc(p.Options, func(o Option) bool { return o.Answers[m.Person.ID] == "" })
	})
}

// PlanRepository writes what is in a trip, whose id a use case got from TripRepository for the person: what isn't in that
// trip is ErrNotFound.
type PlanRepository interface {
	// AddPlan adds them all or none to a trip with nothing in it yet, each day's events in their order.
	AddPlan(ctx context.Context, trip string, es []Event, ts []Todo, things []Thing) error
	// SaveEvent adds e when its Version is 0, else changes it (ErrChangedSince over a newer one), and puts it in its day
	// as Arrange says.
	SaveEvent(ctx context.Context, trip string, e Event, before *string) error
	DeleteEvent(ctx context.Context, trip, id string) error
	// VoteEvent says whether user wants it.
	VoteEvent(ctx context.Context, trip, id, user string, want bool) error

	// SaveTodo is as SaveEvent, all but Done.
	SaveTodo(ctx context.Context, trip string, t Todo) error
	SetTodoDone(ctx context.Context, trip, id string, done bool) error
	DeleteTodo(ctx context.Context, trip, id string) error

	AddPoll(ctx context.Context, trip string, p Poll) error
	// AnswerPoll replaces user's answers to the options named; ErrNotFound for a closed poll too.
	AnswerPoll(ctx context.Context, trip, id, user string, answers map[string]Answer) error
	ClosePoll(ctx context.Context, trip, id, chosen string) error
	// NudgePoll says it was nudged at at; ErrConflict when it was already since notSince.
	NudgePoll(ctx context.Context, trip, id string, at, notSince time.Time) error
	DeletePoll(ctx context.Context, trip, id string) error
}

// Reminder is a trip starting soon, or a to-do of someone due soon.
type Reminder struct {
	Trip   Trip
	Todo   *Todo
	People []string
}

// ReminderRepository gives each reminder once per date.
type ReminderRepository interface {
	// DueReminders are those not given yet of the days from and to and between, of trips not archived.
	DueReminders(ctx context.Context, from, to string) ([]Reminder, error)
	MarkReminded(ctx context.Context, r Reminder) error
}

// CalendarRepository keeps the secret of each person's calendar link.
type CalendarRepository interface {
	// CalendarToken is user's, "" for none.
	CalendarToken(ctx context.Context, user string) (string, error)
	// SetCalendarToken replaces it, "" for none any more.
	SetCalendarToken(ctx context.Context, user, token string) error
	// UserOfCalendar is whose link token is; ErrNotFound for no one's, or someone banned.
	UserOfCalendar(ctx context.Context, token string) (string, error)
}
