package apps

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"time"

	"github.com/kipit-labs/kipitogether/internal/domain"
)

func (a *Apps) Walks(ctx context.Context, as domain.Asker, from, to time.Time) ([]domain.Walk, error) {
	ws := []domain.Walk{}
	between := url.Values{"from": {from.UTC().Format(time.RFC3339)}, "to": {to.UTC().Format(time.RFC3339)}}
	_, err := a.ask(ctx, "kipitrek", as, call{method: http.MethodGet, path: "/walks?" + between.Encode(), out: &ws})
	if errors.Is(err, errNone) { // or a kipitrek older than walks
		return nil, nil
	}
	return ws, err
}

func (a *Apps) Walk(ctx context.Context, as domain.Asker, id string) (domain.Walk, error) {
	var w domain.Walk
	_, err := a.ask(ctx, "kipitrek", as, call{method: http.MethodGet, path: "/walks/" + url.PathEscape(id), out: &w})
	if errors.Is(err, errNone) {
		return w, domain.ErrNotFound
	}
	return w, err
}
