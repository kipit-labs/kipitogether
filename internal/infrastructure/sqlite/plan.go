package sqlite

import (
	"context"
	"errors"
	"time"

	"github.com/uptrace/bun"

	"github.com/kipit-labs/kipitrip/internal/domain"
)

var (
	_ domain.PlanRepository     = (*Store)(nil)
	_ domain.ReminderRepository = (*Store)(nil)
)

type eventRow struct {
	bun.BaseModel `bun:"table:events,alias:e"`

	ID       string `bun:"id,pk"`
	GroupID  string
	Day      int
	Position int
	Title    string
	Note     string
	Place    string
	Starts   string
	Ends     string
	Paper    string
	Version  int
}

func (r eventRow) domain() domain.Event {
	return domain.Event{ID: r.ID, Day: r.Day, Title: r.Title, Note: r.Note, Place: r.Place, Starts: r.Starts, Ends: r.Ends,
		Paper: r.Paper, Votes: []string{}, Version: r.Version}
}

type todoRow struct {
	bun.BaseModel `bun:"table:todos,alias:todo"`

	ID       string `bun:"id,pk"`
	GroupID  string
	Text     string
	PersonID string `bun:",nullzero"`
	Due      string
	Done     bool
	Version  int
}

type pollRow struct {
	bun.BaseModel `bun:"table:polls,alias:poll"`

	ID        string `bun:"id,pk"`
	GroupID   string
	Question  string
	Dates     bool
	CreatedBy string `bun:",nullzero"`
	Closed    bool
	Chosen    string
	NudgedAt  *time.Time
}

type optionRow struct {
	bun.BaseModel `bun:"table:poll_options,alias:o"`

	ID       string `bun:"id,pk"`
	PollID   string
	Position int
	Starts   string
	Ends     string
	Text     string
}

// GetPlan reads the trip in one transaction, so its parts agree. Votes, answers and to-dos of someone who left are kept,
// and left out: they may come back.
func (s *Store) GetPlan(ctx context.Context, user, id string) (domain.Plan, error) {
	trip, err := s.GetTrip(ctx, user, id)
	if err != nil {
		return domain.Plan{}, err
	}
	return s.planOf(ctx, trip)
}

// planOf is trip whole, whoever asks.
func (s *Store) planOf(ctx context.Context, trip domain.Trip) (domain.Plan, error) {
	id := trip.ID
	p := domain.Plan{Trip: trip, Guests: []domain.Guest{}, Events: []domain.Event{}, Todos: []domain.Todo{}, Packing: []domain.Thing{}, Polls: []domain.Poll{}}
	err := s.db.RunInTx(ctx, nil, func(ctx context.Context, tx bun.Tx) (err error) {
		if p.Members, err = members(ctx, tx, id); err != nil {
			return err
		}
		if err := readGuests(ctx, tx, &p); err != nil {
			return mapErr(err)
		}
		if err := readEvents(ctx, tx, &p); err != nil {
			return mapErr(err)
		}
		if err := tx.NewRaw(`SELECT id, text, due, done, version,
			CASE WHEN person_id IN (SELECT user_id FROM group_members WHERE group_id = ?0) THEN person_id
			ELSE coalesce((SELECT guest_id FROM guest_todos WHERE todo_id = todos.id), '') END AS person
			FROM todos WHERE group_id = ?0 ORDER BY done, due = '', due, id`, id).Scan(ctx, &p.Todos); err != nil {
			return mapErr(err)
		}
		if err := readPacking(ctx, tx, &p); err != nil {
			return mapErr(err)
		}
		return mapErr(readPolls(ctx, tx, &p))
	})
	return p, err
}

func readEvents(ctx context.Context, tx bun.Tx, p *domain.Plan) error {
	var events []eventRow
	if err := tx.NewSelect().Model(&events).Where("group_id = ?", p.ID).Order("day", "position").Scan(ctx); err != nil {
		return err
	}
	var votes []struct{ EventID, UserID string }
	if err := tx.NewRaw(`SELECT event_id, user_id FROM (
			SELECT v.event_id, v.user_id, 0 AS guest, m.position FROM event_votes AS v JOIN events AS e ON e.id = v.event_id
				JOIN group_members AS m ON m.group_id = e.group_id AND m.user_id = v.user_id WHERE e.group_id = ?0
			UNION ALL SELECT v.event_id, v.guest_id, 1, 0 FROM guest_event_votes AS v JOIN guests AS g ON g.id = v.guest_id WHERE g.group_id = ?0
		) ORDER BY guest, position, user_id`, p.ID).
		Scan(ctx, &votes); err != nil {
		return err
	}
	hikes, err := readHikes(ctx, tx, p.ID)
	if err != nil {
		return err
	}
	by := map[string][]string{}
	for _, v := range votes {
		by[v.EventID] = append(by[v.EventID], v.UserID)
	}
	for _, r := range events {
		e := r.domain()
		e.Votes, e.Hike = append(e.Votes, by[e.ID]...), hikes[e.ID]
		p.Events = append(p.Events, e)
	}
	return nil
}

func readPolls(ctx context.Context, tx bun.Tx, p *domain.Plan) error {
	var polls []pollRow
	if err := tx.NewSelect().Model(&polls).Where("group_id = ?", p.ID).Order("closed", "id DESC").Scan(ctx); err != nil {
		return err
	}
	var options []optionRow
	if err := tx.NewSelect().Model(&options).Where("poll_id IN (SELECT id FROM polls WHERE group_id = ?)", p.ID).
		Order("position").Scan(ctx); err != nil {
		return err
	}
	var votes []struct {
		OptionID, UserID string
		Answer           domain.Answer
	}
	if err := tx.NewRaw(`SELECT v.option_id, v.user_id, v.answer FROM poll_votes AS v JOIN poll_options AS o ON o.id = v.option_id
		JOIN polls AS p ON p.id = o.poll_id JOIN group_members AS m ON m.group_id = p.group_id AND m.user_id = v.user_id
		WHERE p.group_id = ?0
		UNION ALL SELECT v.option_id, v.guest_id, v.answer FROM guest_poll_votes AS v JOIN guests AS g ON g.id = v.guest_id
		WHERE g.group_id = ?0`, p.ID).Scan(ctx, &votes); err != nil {
		return err
	}
	for _, r := range polls {
		poll := domain.Poll{ID: r.ID, Question: r.Question, Dates: r.Dates, By: r.CreatedBy, Closed: r.Closed, Chosen: r.Chosen,
			NudgedAt: r.NudgedAt, Options: []domain.Option{}}
		for _, o := range options {
			if o.PollID != r.ID {
				continue
			}
			opt := domain.Option{ID: o.ID, Text: o.Text, Starts: o.Starts, Ends: o.Ends, Answers: map[string]domain.Answer{}}
			for _, v := range votes {
				if v.OptionID == o.ID {
					opt.Answers[v.UserID] = v.Answer
				}
			}
			poll.Options = append(poll.Options, opt)
		}
		p.Polls = append(p.Polls, poll)
	}
	return nil
}

// changed tells why an update of the row id of table at a version touched none: it isn't in the trip, or is newer.
func changed(ctx context.Context, tx bun.Tx, table, trip, id string) error {
	there, err := tx.NewSelect().Table(table).Where("id = ? AND group_id = ?", id, trip).Exists(ctx)
	switch {
	case err != nil:
		return mapErr(err)
	case there:
		return domain.ErrChangedSince
	}
	return domain.ErrNotFound
}

func (s *Store) AddPlan(ctx context.Context, trip string, es []domain.Event, ts []domain.Todo, things []domain.Thing) error {
	return s.db.RunInTx(ctx, nil, func(ctx context.Context, tx bun.Tx) error {
		for i, e := range es {
			if _, err := tx.NewInsert().Model(&eventRow{ID: e.ID, GroupID: trip, Day: e.Day, Position: i + 1, Title: e.Title, Note: e.Note,
				Place: e.Place, Starts: e.Starts, Ends: e.Ends, Version: 1}).Exec(ctx); err != nil {
				return mapErr(err)
			}
		}
		for _, t := range ts {
			if _, err := tx.NewInsert().Model(&todoRow{ID: t.ID, GroupID: trip, Text: t.Text, PersonID: t.Person, Version: 1}).Exec(ctx); err != nil {
				return mapErr(err)
			}
		}
		for _, t := range things {
			if err := addThing(ctx, tx, trip, t); err != nil {
				return err
			}
		}
		return nil
	})
}

func (s *Store) SaveEvent(ctx context.Context, trip string, e domain.Event, before *string) error {
	return s.db.RunInTx(ctx, nil, func(ctx context.Context, tx bun.Tx) error {
		r := eventRow{ID: e.ID, GroupID: trip, Day: e.Day, Title: e.Title, Note: e.Note, Place: e.Place, Starts: e.Starts, Ends: e.Ends,
			Paper: e.Paper, Version: e.Version + 1}
		if before == nil { // left where it is in its day; last when it is new there
			var next []string
			if err := tx.NewRaw(`SELECT o.id FROM events AS o JOIN events AS e ON e.id = ? AND o.group_id = e.group_id AND o.day = e.day
				WHERE o.position > e.position AND e.day = ? ORDER BY o.position LIMIT 1`, e.ID, e.Day).Scan(ctx, &next); err != nil {
				return mapErr(err)
			}
			before = new(string)
			if len(next) > 0 {
				before = &next[0]
			}
		}
		if e.Version == 0 {
			if _, err := tx.NewInsert().Model(&r).Exec(ctx); err != nil {
				return mapErr(err)
			}
			if err := addHike(ctx, tx, e); err != nil {
				return err
			}
		} else if err := affected(tx.NewUpdate().Model(&r).Column("day", "title", "note", "place", "starts", "ends", "paper", "version").
			Where("id = ? AND group_id = ? AND version = ?", e.ID, trip, e.Version).Exec(ctx)); errors.Is(err, domain.ErrNotFound) {
			return changed(ctx, tx, "events", trip, e.ID)
		} else if err != nil {
			return err
		}
		var rows []eventRow
		if err := tx.NewSelect().Model(&rows).Where("group_id = ? AND day = ? AND id != ?", trip, e.Day, e.ID).Order("position").Scan(ctx); err != nil {
			return mapErr(err)
		}
		day := make([]domain.Event, len(rows))
		for i, o := range rows {
			day[i] = o.domain()
		}
		for i, o := range domain.Arrange(day, r.domain(), before) {
			if _, err := tx.NewUpdate().Model((*eventRow)(nil)).Set("position = ?", i+1).Where("id = ? AND position != ?", o.ID, i+1).
				Exec(ctx); err != nil {
				return mapErr(err)
			}
		}
		return nil
	})
}

func (s *Store) DeleteEvent(ctx context.Context, trip, id string) error {
	return affected(s.db.NewDelete().Model((*eventRow)(nil)).Where("id = ? AND group_id = ?", id, trip).Exec(ctx))
}

// voters is where those of a kind vote: a table, and the column of who.
type voters struct{ events, polls, who bun.Ident }

var (
	memberVoters = voters{"event_votes", "poll_votes", "user_id"}
	guestVoters  = voters{"guest_event_votes", "guest_poll_votes", "guest_id"}
)

func (s *Store) VoteEvent(ctx context.Context, trip, id, user string, want bool) error {
	return s.voteEvent(ctx, memberVoters, trip, id, user, want)
}

func (s *Store) voteEvent(ctx context.Context, v voters, trip, id, who string, want bool) error {
	// The event's own row is written either way: none says it isn't in the trip.
	return s.db.RunInTx(ctx, nil, func(ctx context.Context, tx bun.Tx) error {
		if there, err := tx.NewSelect().Model((*eventRow)(nil)).Where("id = ? AND group_id = ?", id, trip).Exists(ctx); err != nil {
			return mapErr(err)
		} else if !there {
			return domain.ErrNotFound
		}
		q := "DELETE FROM ?0 WHERE event_id = ?2 AND ?1 = ?3"
		if want {
			q = "INSERT OR IGNORE INTO ?0 (event_id, ?1) VALUES (?2, ?3)"
		}
		_, err := tx.NewRaw(q, v.events, v.who, id, who).Exec(ctx)
		return mapErr(err)
	})
}

func (s *Store) SaveTodo(ctx context.Context, trip string, t domain.Todo) error {
	r := todoRow{ID: t.ID, GroupID: trip, Text: t.Text, PersonID: t.Person, Due: t.Due, Version: t.Version + 1}
	return s.db.RunInTx(ctx, nil, func(ctx context.Context, tx bun.Tx) error {
		guest, err := isGuest(ctx, tx, trip, t.Person)
		if err != nil {
			return err
		}
		if guest {
			r.PersonID = ""
		}
		if t.Version == 0 {
			if _, err := tx.NewInsert().Model(&r).Exec(ctx); err != nil {
				return mapErr(err)
			}
		} else if err := affected(tx.NewUpdate().Model(&r).Column("text", "person_id", "due", "version").
			Where("id = ? AND group_id = ? AND version = ?", t.ID, trip, t.Version).Exec(ctx)); errors.Is(err, domain.ErrNotFound) {
			return changed(ctx, tx, "todos", trip, t.ID)
		} else if err != nil {
			return err
		}
		if _, err := tx.NewRaw("DELETE FROM guest_todos WHERE todo_id = ?", t.ID).Exec(ctx); err != nil || !guest {
			return mapErr(err)
		}
		_, err = tx.NewRaw("INSERT INTO guest_todos (todo_id, guest_id) VALUES (?, ?)", t.ID, t.Person).Exec(ctx)
		return mapErr(err)
	})
}

func (s *Store) SetTodoDone(ctx context.Context, trip, id string, done bool) error {
	return affected(s.db.NewUpdate().Model((*todoRow)(nil)).Set("done = ?", done).Where("id = ? AND group_id = ?", id, trip).Exec(ctx))
}

func (s *Store) DeleteTodo(ctx context.Context, trip, id string) error {
	return affected(s.db.NewDelete().Model((*todoRow)(nil)).Where("id = ? AND group_id = ?", id, trip).Exec(ctx))
}

func (s *Store) AddPoll(ctx context.Context, trip string, p domain.Poll) error {
	return s.db.RunInTx(ctx, nil, func(ctx context.Context, tx bun.Tx) error {
		if _, err := tx.NewInsert().Model(&pollRow{ID: p.ID, GroupID: trip, Question: p.Question, Dates: p.Dates, CreatedBy: p.By}).
			Exec(ctx); err != nil {
			return mapErr(err)
		}
		for i, o := range p.Options {
			if _, err := tx.NewInsert().Model(&optionRow{ID: o.ID, PollID: p.ID, Position: i, Starts: o.Starts, Ends: o.Ends, Text: o.Text}).Exec(ctx); err != nil {
				return mapErr(err)
			}
		}
		return nil
	})
}

func (s *Store) AnswerPoll(ctx context.Context, trip, id, user string, answers map[string]domain.Answer) error {
	return s.answerPoll(ctx, memberVoters, trip, id, user, answers)
}

func (s *Store) answerPoll(ctx context.Context, v voters, trip, id, who string, answers map[string]domain.Answer) error {
	return s.db.RunInTx(ctx, nil, func(ctx context.Context, tx bun.Tx) error {
		for option, a := range answers {
			var there bool
			if err := tx.NewRaw(`SELECT EXISTS (SELECT 1 FROM poll_options AS o JOIN polls AS p ON p.id = o.poll_id
				WHERE o.id = ? AND p.id = ? AND p.group_id = ? AND p.closed = 0)`, option, id, trip).Scan(ctx, &there); err != nil {
				return mapErr(err)
			} else if !there {
				return domain.ErrNotFound
			}
			var err error
			if a == "" {
				_, err = tx.NewRaw("DELETE FROM ?0 WHERE option_id = ?2 AND ?1 = ?3", v.polls, v.who, option, who).Exec(ctx)
			} else {
				_, err = tx.NewRaw(`INSERT INTO ?0 (option_id, ?1, answer) VALUES (?2, ?3, ?4)
					ON CONFLICT DO UPDATE SET answer = excluded.answer`, v.polls, v.who, option, who, a).Exec(ctx)
			}
			if err != nil {
				return mapErr(err)
			}
		}
		return nil
	})
}

func (s *Store) ClosePoll(ctx context.Context, trip, id, chosen string) error {
	return affected(s.db.NewUpdate().Model((*pollRow)(nil)).Set("closed = 1, chosen = ?", chosen).
		Where("id = ? AND group_id = ? AND closed = 0", id, trip).Exec(ctx))
}

func (s *Store) NudgePoll(ctx context.Context, trip, id string, at, notSince time.Time) error {
	err := affected(s.db.NewUpdate().Model((*pollRow)(nil)).Set("nudged_at = ?", stamp(at)).
		Where("id = ? AND group_id = ? AND closed = 0 AND (nudged_at IS NULL OR nudged_at <= ?)", id, trip, stamp(notSince)).Exec(ctx))
	if errors.Is(err, domain.ErrNotFound) {
		return domain.ErrConflict
	}
	return err
}

func (s *Store) DeletePoll(ctx context.Context, trip, id string) error {
	return affected(s.db.NewDelete().Model((*pollRow)(nil)).Where("id = ? AND group_id = ?", id, trip).Exec(ctx))
}

func (s *Store) DueReminders(ctx context.Context, from, to string) ([]domain.Reminder, error) {
	var trips []tripRow
	if err := s.db.NewSelect().Model(&trips).Where("kind = 'trip' AND archived_at IS NULL").
		Where("(starts BETWEEN ?0 AND ?1 AND starts != reminded_for) OR EXISTS (SELECT 1 FROM todos AS d WHERE d.group_id = t.id "+
			"AND d.due BETWEEN ?0 AND ?1 AND d.due != d.reminded_for AND d.done = 0)", from, to).Order("id").Scan(ctx); err != nil {
		return nil, mapErr(err)
	}
	var out []domain.Reminder
	for _, r := range trips {
		ms, err := members(ctx, s.db, r.ID)
		if err != nil {
			return nil, err
		}
		if r.Starts >= from && r.Starts <= to && r.Starts != r.RemindedFor {
			all := domain.Reminder{Trip: r.domain()}
			for _, m := range ms {
				all.People = append(all.People, m.Person.ID)
			}
			out = append(out, all)
		}
		var todos []domain.Todo
		if err := s.db.NewRaw(`SELECT d.id, d.text, d.person_id AS person, d.due FROM todos AS d
			JOIN group_members AS m ON m.group_id = d.group_id AND m.user_id = d.person_id
			WHERE d.group_id = ? AND d.done = 0 AND d.due BETWEEN ? AND ? AND d.due != d.reminded_for ORDER BY d.id`, r.ID, from, to).
			Scan(ctx, &todos); err != nil {
			return nil, mapErr(err)
		}
		for i := range todos {
			out = append(out, domain.Reminder{Trip: r.domain(), Todo: &todos[i], People: []string{todos[i].Person}})
		}
	}
	return out, nil
}

func (s *Store) MarkReminded(ctx context.Context, r domain.Reminder) error {
	if r.Todo != nil {
		return affected(s.db.NewRaw("UPDATE todos SET reminded_for = ? WHERE id = ?", r.Todo.Due, r.Todo.ID).Exec(ctx))
	}
	return affected(s.db.NewRaw("UPDATE groups SET reminded_for = ? WHERE id = ?", r.Trip.Starts, r.Trip.ID).Exec(ctx))
}
