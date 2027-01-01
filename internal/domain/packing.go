package domain

import "context"

// Thing is something to bring: one for the group when Shared, else one each.
type Thing struct {
	ID     string `json:"id"`
	Text   string `json:"text"`
	Shared bool   `json:"shared"`
	// Person is the member or guest who brings what is shared, "" for nobody yet.
	Person string `json:"person"`
	// Packed are the members and guests who have it in their bag: of what is shared, only who brings it.
	Packed []string `json:"packed"`
}

// PackingRepository writes what to bring. As with PlanRepository, what isn't in the trip is ErrNotFound; who is a member
// or a guest of it.
type PackingRepository interface {
	AddThing(ctx context.Context, trip string, t Thing) error
	DeleteThing(ctx context.Context, trip, id string) error
	// SetThingPerson has who bring it, "" for nobody; it is then in no bag.
	SetThingPerson(ctx context.Context, trip, id, who string) error
	// TakeThing has who bring it if nobody does yet, else ErrConflict.
	TakeThing(ctx context.Context, trip, id, who string) error
	SetPacked(ctx context.Context, trip, id, who string, packed bool) error
}
