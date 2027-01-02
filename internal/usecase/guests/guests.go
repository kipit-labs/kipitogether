// Package guests lets people without an account on a trip, each behind a secret link an owner makes them: they see its
// plan, vote, answer and tick off their own to-dos, as long as the link works. What they get is listed in View: money,
// papers, photos, routes and the members' accounts never are.
package guests

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/kipit-labs/kipitid/social/spaces"

	"github.com/kipit-labs/kipitrip/internal/domain"
	"github.com/kipit-labs/kipitrip/internal/ids"
	"github.com/kipit-labs/kipitrip/internal/usecase/cards"
	"github.com/kipit-labs/kipitrip/internal/usecase/plan"
)

const (
	maxName   = 40
	maxGuests = 50
	// seenEvery is how precise Guest.SeenAt is: an open page asks every half minute.
	seenEvery = time.Hour
)

var (
	ErrName = domain.Coded(domain.ErrInvalid, "invalid_guest_name", "a guest's name is 1 to 40 characters")
	ErrFull = domain.Coded(domain.ErrInvalid, "guests_full", "a trip has at most 50 guests")
	// ErrOver is a link for a trip that is over, which would work no more as soon as it is made.
	ErrOver = domain.Coded(domain.ErrInvalid, "guest_trip_over", "the trip has been over for a week")
	// ErrLink is the same for every link that doesn't work, whatever the reason.
	ErrLink = domain.Coded(domain.ErrNotFound, "guest_link_over", "this link no longer works")
)

type Service struct {
	trips   domain.TripRepository
	plan    domain.PlanRepository
	packing domain.PackingRepository
	repo    domain.GuestRepository
	clock   domain.Clock
}

func NewService(trips domain.TripRepository, plan domain.PlanRepository, packing domain.PackingRepository, repo domain.GuestRepository, clock domain.Clock) *Service {
	return &Service{trips: trips, plan: plan, packing: packing, repo: repo, clock: clock}
}

// Made is a guest and the secret of their link, given this once: only its hash is kept.
type Made struct {
	ID    string `json:"id"`
	Token string `json:"token"`
}

// Invite adds a guest to a trip me owns.
func (s *Service) Invite(ctx context.Context, me, trip, name string) (Made, error) {
	p, err := s.trips.GetPlan(ctx, me, trip)
	if err != nil {
		return Made{}, err
	}
	if err := s.mayLink(p.Trip); err != nil {
		return Made{}, err
	}
	name = strings.Join(strings.Fields(name), " ")
	if n := utf8.RuneCountInString(name); n == 0 || n > maxName {
		return Made{}, ErrName
	}
	if len(p.Guests) >= maxGuests {
		return Made{}, ErrFull
	}
	m := Made{ID: ids.New(), Token: newToken()}
	return m, s.repo.AddGuest(ctx, trip, me, domain.Guest{ID: m.ID, Name: name, MadeAt: s.clock.Now()}, hash(m.Token))
}

// Renew gives a guest another link: the one before stops working.
func (s *Service) Renew(ctx context.Context, me, trip, id string) (Made, error) {
	t, err := s.trips.GetTrip(ctx, me, trip)
	if err != nil {
		return Made{}, err
	}
	if err := s.mayLink(t); err != nil {
		return Made{}, err
	}
	m := Made{ID: id, Token: newToken()}
	return m, s.repo.SetGuestLink(ctx, trip, id, hash(m.Token), s.clock.Now())
}

// Remove takes a guest out of a trip me owns, with their votes and answers.
func (s *Service) Remove(ctx context.Context, me, trip, id string) error {
	t, err := s.trips.GetTrip(ctx, me, trip)
	if err != nil {
		return err
	}
	if err := t.Can(spaces.Owner); err != nil {
		return err
	}
	return s.repo.RemoveGuest(ctx, trip, id)
}

func (s *Service) mayLink(t domain.Trip) error {
	if err := t.Can(spaces.Owner); err != nil {
		return err
	}
	if s.over(t, domain.GuestUntil(t, s.clock.Now())) {
		return ErrOver
	}
	return nil
}

func (s *Service) over(t domain.Trip, until string) bool {
	return s.clock.Now().In(t.Location()).Format(time.DateOnly) > until
}

func newToken() string { return rand.Text() + rand.Text() }

func hash(token string) string {
	h := sha256.Sum256([]byte(token))
	return hex.EncodeToString(h[:])
}

// of is the guest behind token, and the trip whole.
func (s *Service) of(ctx context.Context, token string) (domain.Guest, domain.Plan, error) {
	g, p, err := s.repo.GuestOf(ctx, hash(token))
	if errors.Is(err, domain.ErrNotFound) || err == nil && s.over(p.Trip, g.Until) {
		return g, p, ErrLink
	}
	return g, p, err
}

// View is the trip as a guest sees it. A field is here because a guest may know it.
type View struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	// By is who invited them, "" once that account is gone.
	By      string  `json:"by"`
	Until   string  `json:"until"`
	Trip    Trip    `json:"trip"`
	People  []Who   `json:"people"`
	Events  []Event `json:"events"`
	Todos   []Todo  `json:"todos"`
	Packing []Thing `json:"packing"`
	Polls   []Poll  `json:"polls"`
}

type Trip struct {
	Name     string `json:"name"`
	Starts   string `json:"starts"`
	Ends     string `json:"ends"`
	TimeZone string `json:"timeZone"`
}

// Who is someone on the trip.
type Who struct {
	Name  string `json:"name"`
	Guest bool   `json:"guest"`
}

// Event is a domain.Event without its ticket, nor who wants it: Votes says how many, and Mine whether the guest does.
type Event struct {
	ID     string `json:"id"`
	Day    int    `json:"day"`
	Title  string `json:"title"`
	Note   string `json:"note"`
	Place  string `json:"place"`
	Starts string `json:"starts"`
	Ends   string `json:"ends"`
	Hike   *Hike  `json:"hike,omitempty"`
	Votes  int    `json:"votes"`
	Mine   bool   `json:"mine"`
}

// Hike is how long one is, not where it goes.
type Hike struct {
	DistanceM      float64 `json:"distanceM"`
	ElevationGainM float64 `json:"elevationGainM"`
}

// Todo is one of the guest's own.
type Todo struct {
	ID   string `json:"id"`
	Text string `json:"text"`
	Due  string `json:"due"`
	Done bool   `json:"done"`
}

// Thing is something to bring. By is the name of who brings what is shared, "" for nobody yet, and Mine whether that is
// the guest. Packed is whether it is in the bag of who brings it, or in the guest's for what everyone brings, which Count
// have in theirs.
type Thing struct {
	ID     string `json:"id"`
	Text   string `json:"text"`
	Shared bool   `json:"shared"`
	By     string `json:"by"`
	Mine   bool   `json:"mine"`
	Packed bool   `json:"packed"`
	Count  int    `json:"count"`
}

// Poll is an open one: who says what is the members' to see.
type Poll struct {
	ID       string         `json:"id"`
	Question string         `json:"question"`
	By       string         `json:"by"`
	Dates    bool           `json:"dates"`
	Options  []cards.Option `json:"options"`
}

// See is what is behind token.
func (s *Service) See(ctx context.Context, token string) (View, error) {
	g, p, err := s.of(ctx, token)
	if err != nil {
		return View{}, err
	}
	if now := s.clock.Now(); g.SeenAt == nil || now.Sub(*g.SeenAt) >= seenEvery {
		if err := s.repo.SetGuestSeen(ctx, g.ID, now); err != nil {
			return View{}, err
		}
	}
	return view(g, p), nil
}

func view(g domain.Guest, p domain.Plan) View {
	v := View{ID: g.ID, Name: g.Name, By: g.By, Until: g.Until, Trip: Trip{Name: p.Name, Starts: p.Starts, Ends: p.Ends, TimeZone: p.TimeZone},
		People: []Who{}, Events: []Event{}, Todos: []Todo{}, Packing: []Thing{}, Polls: []Poll{}}
	names := map[string]string{}
	for _, m := range p.Members {
		names[m.Person.ID] = m.Person.Name
		v.People = append(v.People, Who{Name: m.Person.Name})
	}
	for _, o := range p.Guests {
		names[o.ID] = o.Name
		v.People = append(v.People, Who{Name: o.Name, Guest: true})
	}
	for _, e := range p.Events {
		o := Event{ID: e.ID, Day: e.Day, Title: e.Title, Note: e.Note, Place: e.Place, Starts: e.Starts, Ends: e.Ends,
			Votes: len(e.Votes), Mine: slices.Contains(e.Votes, g.ID)}
		if e.Hike != nil {
			o.Hike = &Hike{DistanceM: e.Hike.DistanceM, ElevationGainM: e.Hike.ElevationGainM}
		}
		v.Events = append(v.Events, o)
	}
	for _, t := range p.Todos {
		if t.Person == g.ID {
			v.Todos = append(v.Todos, Todo{ID: t.ID, Text: t.Text, Due: t.Due, Done: t.Done})
		}
	}
	for _, t := range p.Packing {
		v.Packing = append(v.Packing, Thing{ID: t.ID, Text: t.Text, Shared: t.Shared, By: names[t.Person], Mine: t.Person == g.ID,
			Packed: slices.Contains(t.Packed, g.ID) || t.Shared && len(t.Packed) > 0, Count: len(t.Packed)})
	}
	for _, o := range p.Polls {
		if !o.Closed {
			v.Polls = append(v.Polls, Poll{ID: o.ID, Question: o.Question, By: names[o.By], Dates: o.Dates, Options: cards.Options(o, g.ID)})
		}
	}
	return v
}

// Vote says whether the guest wants an event.
func (s *Service) Vote(ctx context.Context, token, event string, want bool) error {
	g, p, err := s.of(ctx, token)
	if err != nil {
		return err
	}
	return s.repo.GuestVoteEvent(ctx, p.ID, event, g.ID, want)
}

// Answer gives the guest's answers to a poll's options, "" to take one back.
func (s *Service) Answer(ctx context.Context, token, poll string, answers map[string]domain.Answer) error {
	g, p, err := s.of(ctx, token)
	if err != nil {
		return err
	}
	if err := plan.Answerable(p, poll, answers); err != nil {
		return err
	}
	return s.repo.GuestAnswerPoll(ctx, p.ID, poll, g.ID, answers)
}

// SetTodoDone ticks off a to-do of the guest's own, or takes that back: to them, there are no others.
func (s *Service) SetTodoDone(ctx context.Context, token, todo string, done bool) error {
	g, p, err := s.of(ctx, token)
	if err != nil {
		return err
	}
	if !slices.ContainsFunc(p.Todos, func(t domain.Todo) bool { return t.ID == todo && t.Person == g.ID }) {
		return domain.ErrNotFound
	}
	return s.plan.SetTodoDone(ctx, p.ID, todo, done)
}

// Bring has the guest bring what nobody does yet, or no more.
func (s *Service) Bring(ctx context.Context, token, thing string, mine bool) error {
	g, p, err := s.of(ctx, token)
	if err != nil {
		return err
	}
	return plan.Bring(ctx, s.packing, p, thing, g.ID, mine)
}

// Pack says it is in the guest's bag, or no more: of what is shared, only what they bring.
func (s *Service) Pack(ctx context.Context, token, thing string, packed bool) error {
	g, p, err := s.of(ctx, token)
	if err != nil {
		return err
	}
	return plan.Pack(ctx, s.packing, p, thing, g.ID, domain.ErrNotFound, packed)
}
