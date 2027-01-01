package photos

import (
	"context"
	"io"

	"github.com/kipit-labs/kipitid/social/spaces"

	"github.com/kipit-labs/kipitogether/internal/domain"
)

// StartVideo starts sending a video to the trip's photos, or goes on with the person's own of that name and size.
func (s *Service) StartVideo(ctx context.Context, as domain.Asker, trip, name string, size int64) (domain.VideoUpload, error) {
	t, err := s.trip(ctx, as, trip, spaces.Editor)
	if err != nil {
		return domain.VideoUpload{}, err
	}
	return s.app.StartVideo(ctx, as, t.Space, name, size, t.TimeZone)
}

// SendVideo adds file after the first at bytes of the video id.
func (s *Service) SendVideo(ctx context.Context, as domain.Asker, trip, id string, at int64, file io.Reader) (domain.VideoPiece, error) {
	space, err := s.space(ctx, as, trip, spaces.Editor)
	if err != nil {
		return domain.VideoPiece{}, err
	}
	p, err := s.app.SendVideo(ctx, as, space, id, at, file)
	if err == nil && p.Photo != nil {
		*p.Photo, err = s.one(ctx, trip, *p.Photo, nil)
	}
	return p, err
}

// PictureVideo says what the video id looks like.
func (s *Service) PictureVideo(ctx context.Context, as domain.Asker, trip, id string, picture io.Reader) error {
	space, err := s.space(ctx, as, trip, spaces.Editor)
	if err != nil {
		return err
	}
	return s.app.PictureVideo(ctx, as, space, id, picture)
}

// DropVideo forgets a video not whole yet.
func (s *Service) DropVideo(ctx context.Context, as domain.Asker, trip, id string) error {
	space, err := s.space(ctx, as, trip, spaces.Editor)
	if err != nil {
		return err
	}
	return s.app.DropVideo(ctx, as, space, id)
}
