package plan

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"time"

	"github.com/kipit-labs/kipitid/social/spaces"

	"github.com/kipit-labs/kipitrip/internal/domain"
	"github.com/kipit-labs/kipitrip/internal/ids"
)

const (
	minOptions, maxOptions = 2, 10
	// nudgeEvery is how long a poll waits between two nudges.
	nudgeEvery = 24 * time.Hour
)

var (
	ErrRanges  = domain.Coded(domain.ErrInvalid, "invalid_poll_dates", "a date poll has 2 to 10 different ranges of days, each with a first and a last day in order")
	ErrChoices = domain.Coded(domain.ErrInvalid, "invalid_poll_choices", "a poll of choices has 2 to 10 different ones, of 1 to 120 characters")
	ErrAnswer  = domain.Coded(domain.ErrInvalid, "invalid_answer", "an answer is yes or no, or maybe for dates")
	ErrClosed  = domain.Coded(domain.ErrConflict, "poll_closed", "this poll is closed")
	ErrNudged  = domain.Coded(domain.ErrLimited, "nudged_already", "they were nudged in the last 24 hours")
	ErrChoice  = domain.Coded(domain.ErrInvalid, "invalid_choice", "not one of the poll's dates or choices")
)

// Range is the first and last day of a date poll's option.
type Range struct {
	Starts string `json:"starts"`
	Ends   string `json:"ends"`
}

// ask asks people poll: again at each nudge. Answered or not, it goes with the poll's end.
func (s *Service) ask(from, trip string, poll domain.Poll, people []string) {
	s.tell(domain.Notice{Type: domain.NoticePoll, Group: trip, Thing: poll.ID, Item: fmt.Sprintf("%s %d", poll.ID, s.clock.Now().Unix()),
		From: from, Name: poll.Question}, people)
}

// Ask adds a poll and tells the others: of dates with ranges, of choices with those, a yes / no question with neither. It
// returns its id.
func (s *Service) Ask(ctx context.Context, me, trip, question string, ranges []Range, choices []string) (string, error) {
	p, err := s.plan(ctx, me, trip, spaces.Editor)
	if err != nil {
		return "", err
	}
	poll := domain.Poll{ID: ids.New(), By: me, Dates: len(ranges) > 0}
	if poll.Question, err = title(question); err != nil {
		return "", err
	}
	if len(p.Polls) >= maxItems {
		return "", ErrFull
	}
	if poll.Options, err = options(ranges, choices); err != nil {
		return "", err
	}
	if err := s.repo.AddPoll(ctx, trip, poll); err != nil {
		return "", err
	}
	s.ask(me, trip, poll, others(p.Members, me))
	return poll.ID, nil
}

func options(ranges []Range, choices []string) ([]domain.Option, error) {
	if len(ranges)+len(choices) == 0 {
		return []domain.Option{{ID: ids.New()}}, nil
	}
	var out []domain.Option
	for i, r := range ranges {
		if !validDate(r.Starts) || !validDate(r.Ends) || r.Ends < r.Starts || slices.Contains(ranges[:i], r) {
			return nil, ErrRanges
		}
		out = append(out, domain.Option{ID: ids.New(), Starts: r.Starts, Ends: r.Ends})
	}
	if len(choices) == 0 {
		if len(out) < minOptions || len(out) > maxOptions {
			return nil, ErrRanges
		}
		return out, nil
	}
	for _, c := range choices {
		text, err := title(c)
		if err != nil || slices.ContainsFunc(out, func(o domain.Option) bool { return o.Text == text }) {
			return nil, ErrChoices
		}
		out = append(out, domain.Option{ID: ids.New(), Text: text})
	}
	if len(ranges) > 0 || len(out) < minOptions || len(out) > maxOptions {
		return nil, ErrChoices
	}
	return out, nil
}

// open is one of p's polls, when it still takes answers.
func open(p domain.Plan, id string) (domain.Poll, error) {
	i := slices.IndexFunc(p.Polls, func(o domain.Poll) bool { return o.ID == id })
	if i < 0 {
		return domain.Poll{}, domain.ErrNotFound
	}
	if p.Polls[i].Closed {
		return domain.Poll{}, ErrClosed
	}
	return p.Polls[i], nil
}

// Answer gives me's answers to the poll's options named, "" to take one back.
func (s *Service) Answer(ctx context.Context, me, trip, id string, answers map[string]domain.Answer) error {
	p, err := s.plan(ctx, me, trip, spaces.Viewer)
	if err != nil {
		return err
	}
	if err := Answerable(p, id, answers); err != nil {
		return err
	}
	return s.repo.AnswerPoll(ctx, trip, id, me, answers)
}

// Answerable is nil when one of p's polls takes answers, and these are some it takes.
func Answerable(p domain.Plan, id string, answers map[string]domain.Answer) error {
	poll, err := open(p, id)
	if err != nil {
		return err
	}
	allowed := []domain.Answer{"", domain.Yes, domain.No}
	if poll.Dates {
		allowed = append(allowed, domain.Maybe)
	}
	for _, a := range answers {
		if !slices.Contains(allowed, a) {
			return ErrAnswer
		}
	}
	return nil
}

// Close ends the answers. choice is the option picked, "" for none: of a date poll, the group's dates, which are changed at
// kipitid.
func (s *Service) Close(ctx context.Context, me, trip, id, choice string) error {
	p, err := s.plan(ctx, me, trip, spaces.Editor)
	if err != nil {
		return err
	}
	poll, err := open(p, id)
	if err != nil {
		return err
	}
	if choice != "" {
		i := slices.IndexFunc(poll.Options, func(o domain.Option) bool { return o.ID == choice })
		if i < 0 || !poll.Dates && !poll.Choices() {
			return ErrChoice
		}
	}
	if err := s.repo.ClosePoll(ctx, trip, id, choice); err != nil {
		return err
	}
	s.notices.Withdraw(domain.NoticePoll, id)
	return nil
}

// Nudge reminds those who haven't answered, once a day at most.
func (s *Service) Nudge(ctx context.Context, me, trip, id string) error {
	p, err := s.plan(ctx, me, trip, spaces.Editor)
	if err != nil {
		return err
	}
	poll, err := open(p, id)
	if err != nil {
		return err
	}
	at := s.clock.Now()
	if err := s.repo.NudgePoll(ctx, trip, id, at, at.Add(-nudgeEvery)); errors.Is(err, domain.ErrConflict) {
		return ErrNudged
	} else if err != nil {
		return err
	}
	s.ask(me, trip, poll, others(poll.Missing(p.Members), me))
	return nil
}

func (s *Service) DeletePoll(ctx context.Context, me, trip, id string) error {
	if err := s.may(ctx, me, trip, spaces.Editor); err != nil {
		return err
	}
	if err := s.repo.DeletePoll(ctx, trip, id); err != nil {
		return err
	}
	s.notices.Withdraw(domain.NoticePoll, id)
	return nil
}
