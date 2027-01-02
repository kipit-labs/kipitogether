package sqlite

import (
	"context"
	"database/sql"

	"github.com/kipit-labs/kipitid/client/backend"
	"github.com/pressly/goose/v3"
)

// adopt is migration 00008: kipitid's ids take the place of the app's own, and the accounts go. It can't be undone: go back
// with the snapshot taken before.
var adopt = goose.NewGoMigration(8, &goose.GoFunc{RunDB: func(ctx context.Context, db *sql.DB) error {
	return backend.Adopt(ctx, db, backend.Adoption{Groups: "trips", People: []string{"trip_walks.owner_id"}, GroupRefs: []string{"trip_walks.trip_id"},
		Drop: []string{"push_subscriptions"}})
}}, nil)
