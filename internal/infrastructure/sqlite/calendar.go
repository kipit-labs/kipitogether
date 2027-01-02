package sqlite

import (
	"context"
	"errors"

	"github.com/kipit-labs/kipitrip/internal/domain"
)

var _ domain.CalendarRepository = (*Store)(nil)

func (s *Store) CalendarToken(ctx context.Context, user string) (string, error) {
	var token string
	err := mapErr(s.db.NewRaw("SELECT token FROM calendar_links WHERE user_id = ?", user).Scan(ctx, &token))
	if errors.Is(err, domain.ErrNotFound) {
		return "", nil
	}
	return token, err
}

func (s *Store) SetCalendarToken(ctx context.Context, user, token string) error {
	q := s.db.NewRaw("DELETE FROM calendar_links WHERE user_id = ?", user)
	if token != "" {
		q = s.db.NewRaw("INSERT INTO calendar_links (user_id, token) VALUES (?, ?) ON CONFLICT (user_id) DO UPDATE SET token = excluded.token", user, token)
	}
	_, err := q.Exec(ctx)
	return mapErr(err)
}

func (s *Store) UserOfCalendar(ctx context.Context, token string) (string, error) {
	var user string
	err := s.db.NewRaw("SELECT user_id FROM calendar_links AS l JOIN users AS u ON u.id = l.user_id WHERE l.token = ? AND u.banned = 0", token).Scan(ctx, &user)
	return user, mapErr(err)
}
