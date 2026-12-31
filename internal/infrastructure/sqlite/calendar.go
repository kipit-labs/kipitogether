package sqlite

import (
	"context"

	"github.com/kipit-labs/kipitogether/internal/domain"
)

var _ domain.CalendarRepository = (*Store)(nil)

func (s *Store) CalendarToken(ctx context.Context, user string) (string, error) {
	var token string
	err := mapErr(s.db.NewRaw("SELECT token FROM calendar_links WHERE user_id = ?", user).Scan(ctx, &token))
	if domain.IsKind(err, domain.ErrNotFound) {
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

func (s *Store) UserOfCalendar(ctx context.Context, token string) (domain.User, error) {
	var u userRow
	err := s.users(&u).Where("u.id = (SELECT user_id FROM calendar_links WHERE token = ?)", token).Scan(ctx)
	return u.domain(), mapErr(err)
}
