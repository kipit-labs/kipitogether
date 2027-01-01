package domain

import (
	"context"
	"io"
	"time"
)

// ErrPhoto is a photo kipitdocs refused.
var ErrPhoto = Coded(ErrInvalid, "photo_refused", "a photo is a JPEG, PNG or HEIC file of 50 MB at most")

// ErrVideo is a video kipitdocs refused.
var ErrVideo = Coded(ErrInvalid, "video_refused", "a video is an MP4 or MOV file of 2 GB at most")

// Photos are a trip's in kipitdocs, as they were taken, those that don't say when last: asked for as the person, never
// kept here.
type Photos struct {
	// CanAdd and CanLike are whether the person may from here.
	CanAdd  bool    `json:"canAdd"`
	CanLike bool    `json:"canLike"`
	Photos  []Photo `json:"photos"`
	// More is whether the first added are left out.
	More bool `json:"more"`
	// Uploads are the videos the person didn't finish sending; nil when they may send none, or kipitdocs keeps none yet.
	Uploads []VideoUpload `json:"uploads"`
}

// VideoUpload is a video on its way: Sent of its Size came.
type VideoUpload struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Size int64  `json:"size"`
	Sent int64  `json:"sent"`
}

// VideoPiece answers a piece of one: how much came by now, and the photo it is once all did.
type VideoPiece struct {
	Sent  int64  `json:"sent"`
	Photo *Photo `json:"photo,omitempty"`
}

// Video is what one has over a photo.
type Video struct {
	// Seconds is how long it lasts, 0 when it doesn't say.
	Seconds int   `json:"seconds"`
	Size    int64 `json:"size"`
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
	// Video is set on a video, which is among the photos.
	Video *Video `json:"video,omitempty"`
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
	// Range is which part of it this is, as Content-Range says it; "" for the whole.
	Range string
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
	// PhotoFile is the photo as it came, or it small; the part of it the Range header part asks for, when it isn't "".
	PhotoFile(ctx context.Context, as Asker, space, id string, small bool, part string) (File, error)
	// StartVideo is the one under way for the person's own video of that name and size. zone is where it was taken.
	StartVideo(ctx context.Context, as Asker, space, name string, size int64, zone string) (VideoUpload, error)
	// SendVideo adds file after the first at bytes of the video. When that isn't what came so far nothing is added, and the
	// answer says where to go on from.
	SendVideo(ctx context.Context, as Asker, space, id string, at int64, file io.Reader) (VideoPiece, error)
	// PictureVideo says what the video looks like, before its last piece.
	PictureVideo(ctx context.Context, as Asker, space, id string, picture io.Reader) error
	DropVideo(ctx context.Context, as Asker, space, id string) error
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
