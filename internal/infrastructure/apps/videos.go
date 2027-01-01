package apps

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"strconv"

	"github.com/kipit-labs/kipitogether/internal/domain"
)

func videosOf(space string) string { return "/spaces/" + url.PathEscape(space) + "/videos" }

func videoOf(space, id string) string { return videosOf(space) + "/" + url.PathEscape(id) }

func (a *Apps) StartVideo(ctx context.Context, as domain.Asker, space, name string, size int64, zone string) (domain.VideoUpload, error) {
	var v domain.VideoUpload
	raw, err := json.Marshal(map[string]any{"name": name, "size": size, "zone": zone})
	if err != nil {
		return v, err
	}
	err = a.photo(ctx, as, call{write: true, method: http.MethodPost, path: videosOf(space), kind: "application/json", in: bytes.NewReader(raw),
		out: &v, within: writeFor, refused: domain.ErrVideo})
	return v, err
}

func (a *Apps) SendVideo(ctx context.Context, as domain.Asker, space, id string, at int64, file io.Reader) (domain.VideoPiece, error) {
	var p domain.VideoPiece
	err := a.photo(ctx, as, call{write: true, method: http.MethodPatch, path: videoOf(space, id) + "?at=" + strconv.FormatInt(at, 10),
		kind: "application/octet-stream", in: file, out: &p, within: uploadFor, refused: domain.ErrVideo,
		busy: domain.ErrAppAway}) // the piece before, cut, is still being read: soon it isn't
	return p, err
}

func (a *Apps) PictureVideo(ctx context.Context, as domain.Asker, space, id string, picture io.Reader) error {
	return a.photo(ctx, as, call{write: true, method: http.MethodPut, path: videoOf(space, id) + "/thumb", kind: "application/octet-stream", in: picture,
		within: uploadFor, refused: domain.ErrPhoto})
}

func (a *Apps) DropVideo(ctx context.Context, as domain.Asker, space, id string) error {
	return a.photo(ctx, as, call{write: true, method: http.MethodDelete, path: videoOf(space, id), within: writeFor})
}
