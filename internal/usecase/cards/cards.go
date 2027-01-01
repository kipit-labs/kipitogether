// Package cards says a trip, or a hike of its plan, in a few words: what another kipit app shows of it where people
// talk about it. Only to someone in the trip, as anything of it.
package cards

import (
	"context"
	"math"
	"time"

	"github.com/kipit-labs/kipitogether/internal/domain"
)

// outlinePoints is how many points a hike's outline has at most, or about: a small picture shows no more.
const outlinePoints = 200

type Service struct {
	trips domain.TripRepository
	hikes domain.HikeRepository
	clock domain.Clock
}

func NewService(trips domain.TripRepository, hikes domain.HikeRepository, clock domain.Clock) *Service {
	return &Service{trips: trips, hikes: hikes, clock: clock}
}

// Name is a trip in a list. Starts and Ends are both "" without dates.
type Name struct {
	ID     string `json:"id"`
	Name   string `json:"name"`
	Starts string `json:"starts"`
	Ends   string `json:"ends"`
}

// Trip is a trip's card.
type Trip struct {
	Name
	Members []Member `json:"members"`
	// Next is what comes next in the plan, nil without dates or once it is over.
	Next  *Next      `json:"next"`
	Hikes []HikeName `json:"hikes"`
}

// Member is someone in the trip; AvatarID is their id at kipitid, "" for an account that isn't there.
type Member struct {
	Name     string `json:"name"`
	AvatarID string `json:"avatarId"`
}

// Next is an event: Starts is the clock on the wall there, "" for none.
type Next struct {
	Title  string `json:"title"`
	Date   string `json:"date"`
	Starts string `json:"starts"`
}

// HikeName is a hike of the plan by its event; Date is "" for an idea, or without dates.
type HikeName struct {
	ID             string  `json:"id"`
	Name           string  `json:"name"`
	Date           string  `json:"date"`
	DistanceM      float64 `json:"distanceM"`
	ElevationGainM float64 `json:"elevationGainM"`
}

// Hike is a hike's card. Outline is its track, each point as [lon, lat], thinned to draw small.
type Hike struct {
	HikeName
	Trip    Name           `json:"trip"`
	Outline [][][2]float64 `json:"outline"`
}

// List are the trips me is in, in their own order, those archived left out.
func (s *Service) List(ctx context.Context, me string) ([]Name, error) {
	list, err := s.trips.ListTrips(ctx, me)
	out := []Name{}
	for _, t := range list {
		if t.ArchivedAt == nil {
			out = append(out, nameOf(t))
		}
	}
	return out, err
}

func (s *Service) Trip(ctx context.Context, me, id string) (Trip, error) {
	p, err := s.trips.GetPlan(ctx, me, id)
	if err != nil {
		return Trip{}, err
	}
	c := Trip{Name: nameOf(p.Trip), Members: []Member{}, Next: next(p, s.clock.Now()), Hikes: []HikeName{}}
	for _, m := range p.Members {
		c.Members = append(c.Members, Member{Name: m.Person.Name, AvatarID: m.Person.AvatarID})
	}
	for _, e := range p.Events {
		if e.Hike != nil {
			c.Hikes = append(c.Hikes, hikeName(p.Trip, e))
		}
	}
	return c, nil
}

// Hike is the card of the hike an event of the trip is; ErrNotFound when it isn't one.
func (s *Service) Hike(ctx context.Context, me, trip, event string) (Hike, error) {
	p, err := s.trips.GetPlan(ctx, me, trip)
	if err != nil {
		return Hike{}, err
	}
	for _, e := range p.Events {
		if e.ID == event && e.Hike != nil {
			h, err := s.hikes.EventHike(ctx, trip, event)
			return Hike{HikeName: hikeName(p.Trip, e), Trip: nameOf(p.Trip), Outline: outline(h.Track)}, err
		}
	}
	return Hike{}, domain.ErrNotFound
}

func nameOf(t domain.Trip) Name { return Name{ID: t.ID, Name: t.Name, Starts: t.Starts, Ends: t.Ends} }

func hikeName(t domain.Trip, e domain.Event) HikeName {
	return HikeName{ID: e.ID, Name: e.Title, Date: dateOf(t, e), DistanceM: e.Hike.DistanceM, ElevationGainM: e.Hike.ElevationGainM}
}

func dateOf(t domain.Trip, e domain.Event) string {
	if e.Day == 0 {
		return ""
	}
	return t.Date(e.Day)
}

// next is the first event of p not begun at now. One without a time counts until its day is over.
func next(p domain.Plan, now time.Time) *Next {
	at := now.In(p.Location())
	today, clock := at.Format(time.DateOnly), at.Format("15:04")
	var first *Next
	for _, e := range p.Events {
		d := dateOf(p.Trip, e)
		if d == "" || d < today || d == today && e.Starts != "" && e.Starts < clock || first != nil && d >= first.Date {
			continue
		}
		first = &Next{Title: e.Title, Date: d, Starts: e.Starts}
	}
	return first
}

// outline is a track in about outlinePoints points, the ends of each segment kept, to a meter or so.
func outline(track [][][]float64) [][][2]float64 {
	total := 0
	for _, seg := range track {
		total += len(seg)
	}
	every := total/outlinePoints + 1
	round := func(v float64) float64 { return math.Round(v*1e5) / 1e5 }
	out := [][][2]float64{}
	for _, seg := range track {
		var s [][2]float64
		for i, p := range seg {
			if i%every == 0 || i == len(seg)-1 {
				s = append(s, [2]float64{round(p[0]), round(p[1])})
			}
		}
		out = append(out, s)
	}
	return out
}
