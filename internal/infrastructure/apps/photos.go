package apps

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/url"

	"github.com/kipit-labs/kipitogether/internal/domain"
)

func photosOf(space string) string { return "/spaces/" + url.PathEscape(space) + "/photos" }

func photoOf(space, id string) string { return photosOf(space) + "/" + url.PathEscape(id) }

func (a *Apps) Photos(ctx context.Context, as domain.Asker, space string) (*domain.Photos, error) {
	var p domain.Photos
	app, err := a.ask(ctx, "kipitdocs", as, call{method: http.MethodGet, path: photosOf(space), out: &p})
	if errors.Is(err, errNone) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	p.CanAdd, p.CanLike = p.CanAdd && app.Write, app.Write
	for i := range p.Photos {
		p.Photos[i].CanDelete = p.Photos[i].CanDelete && app.Write
	}
	if !p.CanAdd {
		p.Uploads = nil
	}
	return &p, nil
}

func (a *Apps) AddPhoto(ctx context.Context, as domain.Asker, space string, file io.Reader) (domain.Photo, error) {
	var p domain.Photo
	err := a.photo(ctx, as, call{write: true, method: http.MethodPost, path: photosOf(space), kind: "application/octet-stream", in: file,
		out: &p, within: uploadFor, refused: domain.ErrPhoto})
	return p, err
}

func (a *Apps) PaperPhoto(ctx context.Context, as domain.Asker, space, paper string) (domain.Photo, error) {
	var p domain.Photo
	err := a.photo(ctx, as, call{write: true, method: http.MethodPost, path: papersOf(space) + "/" + url.PathEscape(paper) + "/photo",
		out: &p, within: writeFor, refused: domain.ErrPhoto})
	return p, err
}

func (a *Apps) PhotoFile(ctx context.Context, as domain.Asker, space, id string, small bool, part string) (domain.File, error) {
	what := "/file"
	if small {
		what = "/thumb"
	}
	var f domain.File
	err := a.photo(ctx, as, call{method: http.MethodGet, path: photoOf(space, id) + what, file: &f, part: part, within: watchFor})
	return f, err
}

func (a *Apps) LikePhoto(ctx context.Context, as domain.Asker, space, id string, like bool) error {
	method := http.MethodPut
	if !like {
		method = http.MethodDelete
	}
	return a.photo(ctx, as, call{write: true, method: method, path: photoOf(space, id) + "/like", within: writeFor})
}

func (a *Apps) DeletePhoto(ctx context.Context, as domain.Asker, space, id string) error {
	return a.photo(ctx, as, call{write: true, method: http.MethodDelete, path: photoOf(space, id), within: writeFor})
}

// photo is ask about one.
func (a *Apps) photo(ctx context.Context, as domain.Asker, c call) error {
	_, err := a.ask(ctx, "kipitdocs", as, c)
	if errors.Is(err, errNone) {
		return domain.ErrNotFound
	}
	return err
}
