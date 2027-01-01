// Package calendar gives each person a secret link a calendar app (Google's, Apple's) subscribes to: all their trips'
// events, read only.
package calendar

import (
	"context"
	"crypto/rand"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/kipit-labs/kipitrip/internal/domain"
)

type Service struct {
	repo  domain.CalendarRepository
	trips domain.TripRepository
	clock domain.Clock
}

func NewService(repo domain.CalendarRepository, trips domain.TripRepository, clock domain.Clock) *Service {
	return &Service{repo: repo, trips: trips, clock: clock}
}

// Token is the secret of me's link, "" while they have none.
func (s *Service) Token(ctx context.Context, me string) (string, error) {
	return s.repo.CalendarToken(ctx, me)
}

// Make gives me a new link; the one before stops working.
func (s *Service) Make(ctx context.Context, me string) (string, error) {
	token := rand.Text() + rand.Text()
	return token, s.repo.SetCalendarToken(ctx, me, token)
}

// Remove ends me's link.
func (s *Service) Remove(ctx context.Context, me string) error {
	return s.repo.SetCalendarToken(ctx, me, "")
}

// Feed is the calendar behind token, as iCalendar (RFC 5545): the trips its owner is in now, those without dates left
// out. ErrNotFound for a link no more, or of someone banned.
func (s *Service) Feed(ctx context.Context, token string) (string, error) {
	u, err := s.repo.UserOfCalendar(ctx, token)
	if err != nil {
		return "", err
	}
	if u.BannedAt != nil || u.KipitidBanned {
		return "", domain.ErrNotFound
	}
	list, err := s.trips.ListTrips(ctx, u.ID)
	if err != nil {
		return "", err
	}
	c := &ics{stamp: s.clock.Now().UTC().Format(utc)}
	c.line("BEGIN", "VCALENDAR")
	c.line("VERSION", "2.0")
	c.line("PRODID", "-//kipit-labs//kipitrip//EN")
	c.line("X-WR-CALNAME", "kipitrip")
	for _, t := range list {
		if t.Starts == "" {
			continue
		}
		p, err := s.trips.GetPlan(ctx, u.ID, t.ID)
		if domain.IsKind(err, domain.ErrNotFound) {
			continue // left meanwhile
		} else if err != nil {
			return "", err
		}
		c.trip(p)
	}
	c.line("END", "VCALENDAR")
	return c.String(), nil
}

const (
	utc = "20060102T150405Z"
	day = "20060102"
)

type ics struct {
	strings.Builder
	stamp string
}

// line writes a line, folded at 75 bytes between characters.
func (c *ics) line(name, value string) {
	n := 0
	for _, r := range name + ":" + value {
		if size := utf8.RuneLen(r); n+size > 74 {
			c.WriteString("\r\n ")
			n = size
		} else {
			n += size
		}
		c.WriteRune(r)
	}
	c.WriteString("\r\n")
}

var escaper = strings.NewReplacer(`\`, `\\`, ";", `\;`, ",", `\,`, "\r\n", `\n`, "\n", `\n`, "\r", "")

func (c *ics) text(name, value string) {
	if value != "" {
		c.line(name, escaper.Replace(value))
	}
}

func (c *ics) event(id string, times func(), title, place, note string) {
	c.line("BEGIN", "VEVENT")
	// The app's first name stays here: with another, calendars that hold these events would see new ones.
	c.line("UID", id+"@kipitogether")
	c.line("DTSTAMP", c.stamp)
	times()
	c.text("SUMMARY", title)
	c.text("LOCATION", place)
	c.text("DESCRIPTION", note)
	c.line("END", "VEVENT")
}

// allDay is the whole days first to last.
func (c *ics) allDay(first, last string) func() {
	return func() {
		from, _ := time.Parse(time.DateOnly, first)
		to, _ := time.Parse(time.DateOnly, last)
		c.line("DTSTART;VALUE=DATE", from.Format(day))
		c.line("DTEND;VALUE=DATE", to.AddDate(0, 0, 1).Format(day)) // the day after: it isn't in it
		c.line("TRANSP", "TRANSPARENT")
	}
}

func (c *ics) trip(p domain.Plan) {
	c.event(p.ID, c.allDay(p.Starts, p.Ends), p.Name, "", "")
	for _, e := range p.Events {
		if e.Day == 0 {
			continue
		}
		date := p.Date(e.Day)
		times := c.allDay(date, date)
		if e.Starts != "" {
			times = func() {
				from, to := span(p.Trip, e)
				c.line("DTSTART", from.UTC().Format(utc))
				c.line("DTEND", to.UTC().Format(utc))
			}
		}
		c.event(e.ID, times, e.Title, e.Place, e.Note)
	}
}

// span is when e, which has a start, starts and ends: an hour later when it doesn't say.
func span(t domain.Trip, e domain.Event) (from, to time.Time) {
	at := func(clock string) time.Time {
		v, _ := time.ParseInLocation(time.DateOnly+" 15:04", t.Date(e.Day)+" "+clock, t.Location())
		return v
	}
	from = at(e.Starts)
	if e.Ends == "" {
		return from, from.Add(time.Hour)
	}
	if to = at(e.Ends); e.Ends < e.Starts {
		to = to.AddDate(0, 0, 1)
	}
	return from, to
}
