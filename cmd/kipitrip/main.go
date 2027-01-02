package main

import (
	"context"
	"errors"
	"io/fs"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"
	_ "time/tzdata" // the trips' time zones: the image has none

	kipitidclient "github.com/kipit-labs/kipitid/client"
	"github.com/kipit-labs/kipitid/client/backend"

	"github.com/kipit-labs/kipitrip/internal/config"
	httpdelivery "github.com/kipit-labs/kipitrip/internal/delivery/http"
	"github.com/kipit-labs/kipitrip/internal/domain"
	"github.com/kipit-labs/kipitrip/internal/infrastructure/kipitid"
	"github.com/kipit-labs/kipitrip/internal/infrastructure/sqlite"
	"github.com/kipit-labs/kipitrip/internal/usecase/calendar"
	"github.com/kipit-labs/kipitrip/internal/usecase/cards"
	"github.com/kipit-labs/kipitrip/internal/usecase/guests"
	"github.com/kipit-labs/kipitrip/internal/usecase/hikes"
	"github.com/kipit-labs/kipitrip/internal/usecase/papers"
	"github.com/kipit-labs/kipitrip/internal/usecase/plan"
	"github.com/kipit-labs/kipitrip/internal/usecase/reminders"
	"github.com/kipit-labs/kipitrip/internal/usecase/trips"
)

// version is set at build time (-ldflags "-X main.version=...").
var version = "dev"

func main() {
	if err := serve(); err != nil {
		slog.Error("fatal", "err", err)
		os.Exit(1)
	}
}

func serve() error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}

	var level slog.Level
	if err := level.UnmarshalText([]byte(cfg.LogLevel)); err != nil {
		level = slog.LevelInfo
	}
	log := slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: level}))
	slog.SetDefault(log)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	if err := os.MkdirAll(cfg.DataDir, 0o700); err != nil {
		return err
	}
	if err := takeOver(filepath.Join(cfg.DataDir, "kipitogether.db"), cfg.DBPath()); err != nil {
		return err
	}
	st, err := sqlite.Open(ctx, cfg.DBPath())
	if err != nil {
		return err
	}
	defer st.Close()

	app := wire(ctx, cfg, st, domain.SystemClock{}, log)
	go app.kipitid.Run(ctx)
	srv := &http.Server{
		Addr:              cfg.Addr,
		Handler:           app.handler,
		ReadHeaderTimeout: 10 * time.Second,
		IdleTimeout:       2 * time.Minute,
		BaseContext:       func(net.Listener) context.Context { return ctx },
	}

	errc := make(chan error, 1)
	go func() {
		log.Info("kipitrip listening", "addr", cfg.Addr, "version", version)
		errc <- srv.ListenAndServe()
	}()
	select {
	case err := <-errc:
		if !errors.Is(err, http.ErrServerClosed) {
			return err
		}
	case <-ctx.Done():
	}
	shutdown, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	return srv.Shutdown(shutdown)
}

// takeOver gives the database of before 0.13 today's name: starting on an empty one beside it would hide people's trips.
// The file comes last, so that a start cut short is finished by the next.
func takeOver(before, now string) error {
	if _, err := os.Stat(now); !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	for _, of := range []string{"-wal", "-shm", ""} {
		if err := os.Rename(before+of, now+of); err != nil && !errors.Is(err, fs.ErrNotExist) {
			return err
		}
	}
	return nil
}

// wired is the app wire built: its handler, and kipitid to follow (Run).
type wired struct {
	handler http.Handler
	kipitid *backend.Backend
	// remind tells of what is tomorrow, rather than within minutes.
	remind func(context.Context) error
}

// wire builds the app on an open store. What it does beside answering runs until ctx ends.
func wire(ctx context.Context, cfg config.Config, st *sqlite.Store, clock domain.Clock, log *slog.Logger) wired {
	k := backend.New(kipitidclient.Config{Issuer: cfg.OIDCIssuer, ClientID: cfg.OIDCClientID, ClientSecret: cfg.OIDCClientSecret}, st.DB(),
		backend.Options{App: "kipitrip", Groups: st, Log: log})
	queue := k.Notices()
	go queue.Run(ctx)
	notices := kipitid.Notices{Notices: queue}
	plans := plan.NewService(st, st, st, notices, clock)
	s := httpdelivery.Services{Trips: trips.NewService(st, st), Plan: plans, Calendar: calendar.NewService(st, st, clock),
		Papers: papers.NewService(st, clock), Hikes: hikes.NewService(st, st, st, plans), Guests: guests.NewService(st, st, st, st, clock),
		Cards: cards.NewService(st, st, clock)}
	rs := reminders.NewService(st, notices, clock)
	go rs.Run(ctx, log)
	return wired{handler: k.Handler(httpdelivery.New(s, k.Again, log)), kipitid: k, remind: rs.Send}
}
