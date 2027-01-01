package apps

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"

	"github.com/kipit-labs/kipitogether/internal/domain"
)

func (a *Apps) Planned(ctx context.Context, as domain.Asker) (*domain.PlannedHikes, error) {
	p := domain.PlannedHikes{Hikes: []domain.Hike{}}
	app, err := a.ask(ctx, "kipitrek", as, call{method: http.MethodGet, path: "/hikes", out: &p.Hikes})
	if errors.Is(err, errNone) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	p.URL = app.URL + "/plan"
	for i := range p.Hikes {
		p.Hikes[i].URL = hikeURL(app.URL, p.Hikes[i].ID)
	}
	return &p, nil
}

func (a *Apps) Hike(ctx context.Context, as domain.Asker, id string) (domain.Hike, error) {
	var h domain.Hike
	app, err := a.ask(ctx, "kipitrek", as, call{method: http.MethodGet, path: "/hikes/" + url.PathEscape(id), out: &h})
	if errors.Is(err, errNone) {
		return h, domain.ErrNotFound
	}
	if err != nil {
		return h, err
	}
	for _, seg := range h.Track {
		for _, p := range seg {
			if len(p) < 2 {
				return h, fmt.Errorf("%w: a point without a place", domain.ErrAppAway)
			}
		}
	}
	h.URL = hikeURL(app.URL, h.ID)
	return h, nil
}

func hikeURL(app, id string) string { return app + "/hikes/" + url.PathEscape(id) }
