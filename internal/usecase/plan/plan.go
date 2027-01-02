// Package plan holds what is in a trip: the days and ideas, the to-dos, what to bring and the polls. A viewer
// reads, votes, ticks off their own to-dos and says what they bring; an editor changes the rest.
package plan

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/kipit-labs/kipitid/social/spaces"

	"github.com/kipit-labs/kipitrip/internal/domain"
	"github.com/kipit-labs/kipitrip/internal/ids"
)

const (
	MaxTitle = 120
	maxPlace = 200
	maxNote  = 2000
	maxDay   = 366
	// maxItems bounds each of a trip's lists: the screens read them whole.
	maxItems = 500
)

var (
	ErrTitle  = domain.Coded(domain.ErrInvalid, "invalid_title", "a title is 1 to 120 characters")
	ErrText   = domain.Coded(domain.ErrInvalid, "text_too_long", "a place is at most 200 characters, a note 2000")
	ErrDay    = domain.Coded(domain.ErrInvalid, "invalid_day", "not a day of a trip")
	ErrTimes  = domain.Coded(domain.ErrInvalid, "invalid_times", "a start and an end are times like 09:00, and an end needs a start")
	ErrDue    = domain.Coded(domain.ErrInvalid, "invalid_due", "not a date")
	ErrPerson = domain.Coded(domain.ErrInvalid, "not_member", "this person isn't in the trip")
	ErrFull   = domain.Coded(domain.ErrInvalid, "trip_full", "a trip holds at most 500 of these")
)

type Service struct {
	trips   domain.TripRepository
	repo    domain.PlanRepository
	packing domain.PackingRepository
	notices domain.Notices
	clock   domain.Clock
}

func NewService(repo domain.TripRepository, plan domain.PlanRepository, packing domain.PackingRepository, notices domain.Notices, clock domain.Clock) *Service {
	return &Service{trips: repo, repo: plan, packing: packing, notices: notices, clock: clock}
}

// plan is the trip whole, when me may do there what needs at least least.
func (s *Service) plan(ctx context.Context, me, id string, least spaces.Role) (domain.Plan, error) {
	p, err := s.trips.GetPlan(ctx, me, id)
	if err != nil {
		return p, err
	}
	return p, p.Can(least)
}

// may is plan for what needs nothing of the trip but me's role.
func (s *Service) may(ctx context.Context, me, id string, least spaces.Role) error {
	t, err := s.trips.GetTrip(ctx, me, id)
	if err != nil {
		return err
	}
	return t.Can(least)
}

func title(s string) (string, error) {
	s = strings.Join(strings.Fields(s), " ")
	if n := utf8.RuneCountInString(s); n == 0 || n > MaxTitle {
		return "", ErrTitle
	}
	return s, nil
}

func validTime(s string) bool {
	t, err := time.Parse("15:04", s)
	return err == nil && t.Format("15:04") == s
}

func validDate(s string) bool {
	_, err := time.Parse(time.DateOnly, s)
	return err == nil
}

// EventEdit is an event as saved: Before puts it before another of its day, last for "" (nil leaves it where it is), and
// Tell tells the others its new day, time or place.
type EventEdit struct {
	Day     int     `json:"day"`
	Title   string  `json:"title"`
	Note    string  `json:"note"`
	Place   string  `json:"place"`
	Starts  string  `json:"starts"`
	Ends    string  `json:"ends"`
	Paper   string  `json:"paper"` // "" leaves the one it has
	Version int     `json:"version"`
	Before  *string `json:"before"`
	// Hike comes with a new event, from usecase/hikes: never from who saves it.
	Hike *domain.Hike `json:"-"`
	Tell bool         `json:"tell"`
}

// SaveEvent adds an event, or an idea on day 0, for the id "", and changes one otherwise. It returns its id.
func (s *Service) SaveEvent(ctx context.Context, me, trip, id string, in EventEdit) (string, error) {
	p, err := s.plan(ctx, me, trip, spaces.Editor)
	if err != nil {
		return "", err
	}
	e := domain.Event{ID: id, Day: in.Day, Note: strings.TrimSpace(in.Note), Place: strings.TrimSpace(in.Place), Starts: in.Starts,
		Ends: in.Ends, Paper: in.Paper, Hike: in.Hike, Version: in.Version}
	if e.Title, err = title(in.Title); err != nil {
		return "", err
	}
	switch {
	case utf8.RuneCountInString(e.Note) > maxNote || utf8.RuneCountInString(e.Place) > maxPlace:
		return "", ErrText
	case e.Day < 0 || e.Day > maxDay:
		return "", ErrDay
	case e.Starts != "" && !validTime(e.Starts), e.Ends != "" && (!validTime(e.Ends) || e.Starts == "" || e.Ends == e.Starts):
		return "", ErrTimes
	case e.Paper != "" && !ids.Valid(e.Paper):
		return "", domain.ErrInvalid
	}
	if id == "" {
		if len(p.Events) >= maxItems {
			return "", ErrFull
		}
		e.ID, e.Version = ids.New(), 0
		return e.ID, s.repo.SaveEvent(ctx, trip, e, in.Before)
	}
	if e.Version < 1 {
		return "", domain.ErrChangedSince
	}
	i := slices.IndexFunc(p.Events, func(o domain.Event) bool { return o.ID == id })
	if e.Paper == "" && i >= 0 {
		e.Paper = p.Events[i].Paper
	}
	if err := s.repo.SaveEvent(ctx, trip, e, in.Before); err != nil {
		return "", err
	}
	if in.Tell && i >= 0 && e.Day > 0 {
		if was := p.Events[i]; was.Day != e.Day || was.Starts != e.Starts || was.Ends != e.Ends || was.Place != e.Place {
			s.tell(domain.Notice{Type: domain.NoticeMoved, Group: trip, Thing: id, Item: fmt.Sprintf("%s %d", id, e.Version+1), From: me, Name: e.Title}, others(p.Members, me))
		}
	}
	return id, nil
}

func (s *Service) DeleteEvent(ctx context.Context, me, trip, id string) error {
	if err := s.may(ctx, me, trip, spaces.Editor); err != nil {
		return err
	}
	if err := s.repo.DeleteEvent(ctx, trip, id); err != nil {
		return err
	}
	s.notices.Withdraw(domain.NoticeMoved, id)
	return nil
}

// VoteEvent says whether me wants it.
func (s *Service) VoteEvent(ctx context.Context, me, trip, id string, want bool) error {
	if err := s.may(ctx, me, trip, spaces.Viewer); err != nil {
		return err
	}
	return s.repo.VoteEvent(ctx, trip, id, me, want)
}

// SaveTodo adds t for the id "", and changes one otherwise, all but whether it is done. It returns its id.
func (s *Service) SaveTodo(ctx context.Context, me, trip string, t domain.Todo) (string, error) {
	p, err := s.plan(ctx, me, trip, spaces.Editor)
	if err != nil {
		return "", err
	}
	if t.Text, err = title(t.Text); err != nil {
		return "", err
	}
	if t.Due != "" && !validDate(t.Due) {
		return "", ErrDue
	}
	if t.Person != "" && !isMember(p, t.Person) && !isGuest(p, t.Person) {
		return "", ErrPerson
	}
	if t.ID == "" {
		if len(p.Todos) >= maxItems {
			return "", ErrFull
		}
		t.ID, t.Version = ids.New(), 0
	} else if t.Version < 1 {
		return "", domain.ErrChangedSince
	}
	if err := s.repo.SaveTodo(ctx, trip, t); err != nil {
		return "", err
	}
	if i := slices.IndexFunc(p.Todos, func(o domain.Todo) bool { return o.ID == t.ID }); i >= 0 && (p.Todos[i].Due != t.Due || p.Todos[i].Person != t.Person) {
		s.notices.Withdraw(domain.NoticeDue, t.ID)
	}
	return t.ID, nil
}

// SetTodoDone ticks a to-do off, or takes that back: an editor any, a viewer their own.
func (s *Service) SetTodoDone(ctx context.Context, me, trip, id string, done bool) error {
	p, err := s.plan(ctx, me, trip, spaces.Viewer)
	if err != nil {
		return err
	}
	if mine := slices.ContainsFunc(p.Todos, func(t domain.Todo) bool { return t.ID == id && t.Person == me }); !mine {
		if err := p.Can(spaces.Editor); err != nil {
			return err
		}
	}
	if err := s.repo.SetTodoDone(ctx, trip, id, done); err != nil {
		return err
	}
	if done {
		s.notices.Withdraw(domain.NoticeDue, id)
	}
	return nil
}

func (s *Service) DeleteTodo(ctx context.Context, me, trip, id string) error {
	if err := s.may(ctx, me, trip, spaces.Editor); err != nil {
		return err
	}
	if err := s.repo.DeleteTodo(ctx, trip, id); err != nil {
		return err
	}
	s.notices.Withdraw(domain.NoticeDue, id)
	return nil
}

// tell tells people of n, unless there is nobody to.
func (s *Service) tell(n domain.Notice, people []string) {
	if n.To = people; len(people) > 0 {
		s.notices.Tell(n)
	}
}

func isMember(p domain.Plan, id string) bool {
	return slices.ContainsFunc(p.Members, func(m domain.Member) bool { return m.Person.ID == id })
}

func isGuest(p domain.Plan, id string) bool {
	return slices.ContainsFunc(p.Guests, func(g domain.Guest) bool { return g.ID == id })
}

// others are the ids of members but me.
func others(members []domain.Member, me string) []string {
	var out []string
	for _, m := range members {
		if m.Person.ID != me {
			out = append(out, m.Person.ID)
		}
	}
	return out
}
