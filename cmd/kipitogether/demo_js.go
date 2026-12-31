package main

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"os"

	"github.com/kipit-labs/kipitidy/demo"
	"github.com/kipit-labs/kipitogether/internal/config"
	"github.com/kipit-labs/kipitogether/internal/domain"
	"github.com/kipit-labs/kipitogether/internal/infrastructure/sqlite"
	"github.com/kipit-labs/kipitogether/internal/infrastructure/webpush"
)

// The website's demo: this server built for the browser (make demo), its database in the tab's memory. It answers the
// requests web/src/demo hands it instead of listening. The page's own address and settings are in the environment.

func init() { serveDemo = runDemo }

func runDemo() error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	cfg.Version = version
	log := slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: slog.LevelError}))
	ctx := context.Background()
	st, err := sqlite.Open(ctx, cfg.DBPath())
	if err != nil {
		return err
	}
	app, err := wire(ctx, cfg, st, webpush.Sender{}, domain.SystemClock{}, log)
	if err != nil {
		return err
	}
	demo.Serve(ctx, seedable(app.handler, st))
	return nil
}

// seedable also runs the statements web/src/demo/seed.ts posts, each a query and its arguments: the database is the tab's
// own, and the people it adds never sign in.
func seedable(app http.Handler, st *sqlite.Store) http.Handler {
	mux := http.NewServeMux()
	mux.Handle("/", app)
	mux.HandleFunc("POST /api/demo/sql", func(w http.ResponseWriter, r *http.Request) {
		var statements []struct {
			Query string
			Args  []any
		}
		err := json.NewDecoder(r.Body).Decode(&statements)
		for _, s := range statements {
			if err == nil {
				err = st.Exec(r.Context(), s.Query, s.Args...)
			}
		}
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	})
	return mux
}
