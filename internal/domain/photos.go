package domain

import (
	"context"
	"io"
	"time"
)

// ErrPhoto is a photo kipitdocs refused.
var ErrPhoto = Coded(ErrInvalid, "photo_refused", "a photo is a JPEG or PNG file of 50 MB at most")

// Photos are a trip's in kipitdocs, as they were taken, those that don't say when last: asked for as the person, never
// kept here.
type Photos struct {
	// CanAdd and CanLike are whether the person may from here.
	CanAdd  bool    `json:"canAdd"`
	CanLike bool    `json:"canLike"`
	Photos  []Photo `json:"photos"`
	// More is whether the first added are left out.
	More bool `json:"more"`
}

// Photo is one, by its id there.
type Photo struct {
	ID string `json:"id"`
	// By is who added it, nil once they are gone.
	By *PhotoBy `json:"by,omitempty"`
	// TakenAt is what the camera's clock said, 2027-06-12T12:48:00, "" when it didn't.
	TakenAt string `json:"takenAt"`
	// Shift is the minutes TakenAt was moved by, for a camera whose clock was wrong.
	Shift   int       `json:"shift"`
	AddedAt time.Time `json:"addedAt"`
	// Width and Height are as it is seen.
	Width     int  `json:"width"`
	Height    int  `json:"height"`
	Likes     int  `json:"likes"`
	Liked     bool `json:"liked"`
	CanDelete bool `json:"canDelete"`
}

// PhotoBy is a person by their id at kipitid, which a member's AvatarID is, and the name they have in kipitdocs.
type PhotoBy struct {
	Kipitid string `json:"kipitid"`
	Name    string `json:"name"`
}

// File is one another app keeps, as it comes. Who gets it closes it.
type File struct {
	io.ReadCloser
	Type string
	// Size is -1 when it isn't known.
	Size int64
}

// PhotosApp is kipitdocs, asked as a person about a space of kipitid's. All but Photos are ErrNotFound when it would be
// nil.
type PhotosApp interface {
	// Photos is nil when there is nothing to show them: no kipitdocs here, or none they may use.
	Photos(ctx context.Context, as Asker, space string) (*Photos, error)
	// AddPhoto gives the one the space has already for the same file.
	AddPhoto(ctx context.Context, as Asker, space string, file io.Reader) (Photo, error)
	// PaperPhoto makes a paper just added a photo: it is no paper any more.
	PaperPhoto(ctx context.Context, as Asker, space, paper string) (Photo, error)
	// PhotoFile is the photo as it came, or it small.
	PhotoFile(ctx context.Context, as Asker, space, id string, small bool) (File, error)
	LikePhoto(ctx context.Context, as Asker, space, id string, like bool) error
	// DeletePhoto is ErrRole for who neither added it nor owns the trip.
	DeletePhoto(ctx context.Context, as Asker, space, id string) error
}

// ClockRepository holds how far off people's cameras were on a trip, in minutes to add, by their id at kipitid.
type ClockRepository interface {
	PhotoClocks(ctx context.Context, trip string) (map[string]int, error)
	// SetPhotoClock forgets it for 0.
	SetPhotoClock(ctx context.Context, trip, kipitid string, minutes int) error
}
