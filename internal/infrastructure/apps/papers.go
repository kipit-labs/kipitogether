package apps

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/url"

	"github.com/kipit-labs/kipitogether/internal/domain"
)

func papersOf(space string) string { return "/spaces/" + url.PathEscape(space) + "/documents" }

// paper is one as kipitdocs says it.
type paper struct {
	domain.Paper
	Text string `json:"text"`
}

func (p paper) domain() domain.Paper {
	p.Paper.Text = p.Text
	return p.Paper
}

func (a *Apps) Papers(ctx context.Context, as domain.Asker, space string) (*domain.Papers, error) {
	var p struct {
		Space string `json:"space"`
		domain.Papers
	}
	app, err := a.ask(ctx, "kipitdocs", as, call{method: http.MethodGet, path: papersOf(space), out: &p})
	if errors.Is(err, errNone) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	p.URL = app.URL + "/spaces/" + url.PathEscape(p.Space)
	p.CanAdd = p.CanAdd && app.Write
	return &p.Papers, nil
}

func (a *Apps) AddPaper(ctx context.Context, as domain.Asker, space, name string, file io.Reader) (domain.Paper, error) {
	return a.paper(ctx, as, call{write: true, method: http.MethodPost, path: papersOf(space) + "?" + url.Values{"name": {name}}.Encode(),
		kind: "application/octet-stream", in: file, within: uploadFor, refused: domain.ErrPaper})
}

func (a *Apps) Paper(ctx context.Context, as domain.Asker, space, id string) (domain.Paper, error) {
	return a.paper(ctx, as, call{method: http.MethodGet, path: papersOf(space) + "/" + url.PathEscape(id)})
}

func (a *Apps) paper(ctx context.Context, as domain.Asker, c call) (domain.Paper, error) {
	var p paper
	c.out = &p
	_, err := a.ask(ctx, "kipitdocs", as, c)
	if errors.Is(err, errNone) {
		return domain.Paper{}, domain.ErrNotFound
	}
	return p.domain(), err
}
