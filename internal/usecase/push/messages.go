package push

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/kipit-labs/kipitogether/internal/domain"
)

// What each notification says, in English or French: the recipient's language, not the sender's.

func pick(fr bool, en, frText string) string {
	if fr {
		return frText
	}
	return en
}

var (
	days     = [2][7]string{{"Sun", "Mon", "Tue", "Wed", "Thu", "Fri", "Sat"}, {"dim.", "lun.", "mar.", "mer.", "jeu.", "ven.", "sam."}}
	months   = [2][12]string{{"January", "February", "March", "April", "May", "June", "July", "August", "September", "October", "November", "December"}, {"janvier", "février", "mars", "avril", "mai", "juin", "juillet", "août", "septembre", "octobre", "novembre", "décembre"}}
	language = map[bool]int{true: 1}
)

// dayOf names day n of t: "Fri 11 June", or "Day 2" without dates.
func dayOf(fr bool, t domain.Trip, n int) string {
	d, err := time.Parse(time.DateOnly, t.Date(n))
	if err != nil {
		return fmt.Sprintf(pick(fr, "Day %d", "Jour %d"), n)
	}
	l := language[fr]
	return fmt.Sprintf("%s %d %s", days[l][d.Weekday()], d.Day(), months[l][d.Month()-1])
}

// Changed tells people when and where e now is.
func (s *Service) Changed(ctx context.Context, t domain.Trip, e domain.Event, people []string) {
	s.notify(ctx, people, func(fr bool) domain.PushMessage {
		now := []string{dayOf(fr, t, e.Day)}
		for _, part := range []string{strings.ReplaceAll(e.Starts, ":", pick(fr, ":", " h ")), e.Place} {
			if part != "" {
				now = append(now, part)
			}
		}
		return domain.PushMessage{Title: pick(fr, "Changed: ", "Changement : ") + e.Title, Body: strings.Join(now, ", "),
			URL: "/trips/" + t.ID + "/plan", Tag: "event-" + e.ID}
	})
}

// Asked tells people from has a question for them.
func (s *Service) Asked(ctx context.Context, from domain.User, t domain.Trip, p domain.Poll, people []string) {
	s.poll(ctx, t, p, people, func(fr bool) string { return from.Name + pick(fr, " asks", " demande") })
}

// Nudge reminds people of a question they haven't answered.
func (s *Service) Nudge(ctx context.Context, from domain.User, t domain.Trip, p domain.Poll, people []string) {
	s.poll(ctx, t, p, people, func(fr bool) string {
		return from.Name + pick(fr, " is waiting for your answer", " attend votre réponse")
	})
}

func (s *Service) poll(ctx context.Context, t domain.Trip, p domain.Poll, people []string, title func(fr bool) string) {
	s.notify(ctx, people, func(fr bool) domain.PushMessage {
		return domain.PushMessage{Title: title(fr), Body: p.Question + " (" + t.Name + ")", URL: "/trips/" + t.ID + "/polls/" + p.ID, Tag: "poll-" + p.ID}
	})
}

// Tomorrow tells people of r: their to-do is due tomorrow, or the trip starts then.
func (s *Service) Tomorrow(ctx context.Context, r domain.Reminder) {
	s.notify(ctx, r.People, func(fr bool) domain.PushMessage {
		if r.Todo != nil {
			return domain.PushMessage{Title: pick(fr, "To do by tomorrow", "À faire d'ici demain"), Body: r.Todo.Text + " (" + r.Trip.Name + ")",
				URL: "/trips/" + r.Trip.ID + "/to-dos", Tag: "todo-" + r.Todo.ID}
		}
		return domain.PushMessage{Title: pick(fr, r.Trip.Name+" starts tomorrow", r.Trip.Name+" commence demain"),
			URL: "/trips/" + r.Trip.ID, Tag: "trip-" + r.Trip.ID}
	})
}
