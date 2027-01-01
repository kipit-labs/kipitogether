// Package http exposes the use cases over JSON/HTTP.
package http

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"time"

	"github.com/kipit-labs/kipitid/accounts"
	"github.com/kipit-labs/kipitid/accounts/accountshttp"
	"github.com/kipit-labs/kipitid/client"
	"github.com/kipit-labs/kipitid/social"
	"github.com/kipit-labs/kipitid/social/socialhttp"

	"github.com/kipit-labs/kipitogether/internal/config"
	"github.com/kipit-labs/kipitogether/internal/domain"
	"github.com/kipit-labs/kipitogether/internal/usecase/calendar"
	"github.com/kipit-labs/kipitogether/internal/usecase/cards"
	"github.com/kipit-labs/kipitogether/internal/usecase/guests"
	"github.com/kipit-labs/kipitogether/internal/usecase/hikes"
	"github.com/kipit-labs/kipitogether/internal/usecase/money"
	"github.com/kipit-labs/kipitogether/internal/usecase/papers"
	"github.com/kipit-labs/kipitogether/internal/usecase/photos"
	"github.com/kipit-labs/kipitogether/internal/usecase/plan"
	"github.com/kipit-labs/kipitogether/internal/usecase/push"
	"github.com/kipit-labs/kipitogether/internal/usecase/trips"
	"github.com/kipit-labs/kipitogether/internal/usecase/users"
)

// Codes the API itself answers with, next to domain.Codes, accounts.Codes and accountshttp.Codes; each needs a
// translation under errors.<code> in web/src/locales.
var apiCodes = []string{codeKipitidAway}

const codeKipitidAway = "kipitid_unavailable"

// Services are the use cases the API serves.
type Services struct {
	// Accounts is the accounts module's service; Users kipitogether's own of the accounts.
	Accounts *accounts.Service[domain.User]
	Users    *users.Service
	Trips    *trips.Service
	Plan     *plan.Service
	Push     *push.Service
	Calendar *calendar.Service
	Money    *money.Service
	Papers   *papers.Service
	Photos   *photos.Service
	Hikes    *hikes.Service
	Guests   *guests.Service
	// Cards are what other apps show of a trip.
	Cards *cards.Service
	// Social makes friends, at kipitid: nil when not connected to it.
	Social socialhttp.Service
	// PasskeysOff is whether Accounts has no passkeys (the app URL isn't at a domain name): their routes aren't served.
	PasskeysOff bool
	// Poke is kipitid's poke, when connected to it: nil otherwise.
	Poke http.HandlerFunc
	// Picture is a person's picture of that version, from kipitid: nil when not connected to it.
	Picture func(ctx context.Context, id, version string) ([]byte, error)
	// Theme is the look to take from kipitid, zero for the app's own: nil when not connected to it.
	Theme func() client.Theme
	// Person is the account of kipitid's subject here, for its passes (world.go): nil when not connected to it, and the
	// routes that take them aren't served.
	Person func(ctx context.Context, subject string) (domain.User, error)
	// Kipitid is whether the provider is kipitid: its account page then links back here.
	Kipitid bool
}

type API struct {
	acc      *accountshttp.Server[domain.User]
	accounts *accounts.Service[domain.User]
	cfg      config.Config
	log      *slog.Logger
	limiter  accountshttp.Limiter // forged sign-in callbacks, per network
	oidc     *client.Client       // nil: no provider
	kipitid  bool
	theme    func() client.Theme // nil: not connected to kipitid
	handler  http.Handler
}

func New(s Services, cfg config.Config, log *slog.Logger) *API {
	a := &API{accounts: s.Accounts, cfg: cfg, log: log, limiter: accountshttp.NewLimiter(10, 15*time.Minute), kipitid: s.Kipitid, theme: s.Theme}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/health", func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusNoContent) })
	if cfg.OIDCIssuer != "" {
		a.oidc = newOIDC(a)
		mux.HandleFunc("GET "+client.StartPath, a.oidc.Start)
		mux.HandleFunc("GET "+client.CallbackPath, a.oidcCallback)
	}
	if s.Poke != nil {
		mux.HandleFunc("POST "+client.PokePath, s.Poke)
	}
	a.mountAccounts(mux, s)
	a.mountTrips(mux, s.Trips)
	a.mountPlan(mux, s.Plan)
	a.mountMoney(mux, s.Money)
	a.mountPapers(mux, s.Papers)
	a.mountPhotos(mux, s.Photos)
	a.mountVideos(mux, s.Photos)
	a.mountHikes(mux, s.Hikes)
	a.mountWalks(mux, s.Hikes)
	a.mountGuests(mux, s.Guests)
	a.mountPush(mux, s.Push)
	a.mountCalendar(mux, s.Calendar)
	if s.Person != nil {
		a.mountWorld(mux, s)
	}
	so := socialhttp.Options{Picture: s.Picture,
		CurrentUser: func(r *http.Request) (string, bool) { id := a.me(r).ID; return id, id != "" },
		WriteError:  func(w http.ResponseWriter, _ *http.Request, err error) { a.fail(w, err) }}
	if s.Social != nil {
		socialhttp.Mount(mux, s.Social, so)
	} else {
		mux.HandleFunc(socialhttp.PictureRoute, so.ServePicture)
	}
	mux.HandleFunc("/api/", func(w http.ResponseWriter, _ *http.Request) {
		writeError(w, http.StatusNotFound, accountshttp.CodeNotFound, "no such endpoint", nil)
	})
	a.handler = a.acc.Protect(mux)
	return a
}

func (a *API) ServeHTTP(w http.ResponseWriter, r *http.Request) { a.handler.ServeHTTP(w, r) }

func (a *API) fail(w http.ResponseWriter, err error) { fail(a.log, w, err) }

// fail answers err: a coded error with its status and code, a kind of failure with the accounts module's code.
func fail(log *slog.Logger, w http.ResponseWriter, err error) {
	var ce *domain.Error
	var se *social.Error
	switch {
	case errors.As(err, &ce):
		writeError(w, status(ce.Kind), ce.Code, ce.Msg, ce.Params)
	case errors.As(err, &se):
		writeError(w, status(se.Kind), se.Code, se.Msg, se.Params)
	case errors.Is(err, client.ErrUnavailable):
		log.Warn("kipitid can't be reached", "err", err)
		writeError(w, http.StatusServiceUnavailable, codeKipitidAway, "kipitid can't be reached: try again shortly", nil)
	case domain.IsKind(err, domain.ErrUnauthorized):
		writeError(w, http.StatusUnauthorized, accounts.ErrSignedOut.Code, accounts.ErrSignedOut.Msg, nil)
	case domain.IsKind(err, domain.ErrInvalid):
		writeError(w, http.StatusBadRequest, accountshttp.CodeInvalid, err.Error(), nil)
	case domain.IsKind(err, domain.ErrNotFound):
		writeError(w, http.StatusNotFound, accountshttp.CodeNotFound, "not found", nil)
	case domain.IsKind(err, domain.ErrConflict):
		writeError(w, http.StatusConflict, accountshttp.CodeConflict, "already exists", nil)
	case errors.Is(err, context.Canceled), errors.Is(err, io.ErrUnexpectedEOF):
		// The client went away (a reload, a closed tab, a body cut short): nobody reads the answer.
		log.Debug("request canceled", "err", err)
		w.WriteHeader(499)
	default:
		log.Error("request failed", "err", err)
		writeError(w, http.StatusInternalServerError, accountshttp.CodeInternal, "internal error", nil)
	}
}

// status is the HTTP status of a coded error's kind, kipitogether's or the accounts module's.
func status(kind error) int {
	switch {
	case domain.IsKind(kind, domain.ErrUnauthorized):
		return http.StatusUnauthorized
	case domain.IsKind(kind, domain.ErrForbidden):
		return http.StatusForbidden
	case domain.IsKind(kind, domain.ErrNotFound):
		return http.StatusNotFound
	case domain.IsKind(kind, domain.ErrConflict):
		return http.StatusConflict
	case domain.IsKind(kind, domain.ErrLimited):
		return http.StatusTooManyRequests
	case domain.IsKind(kind, domain.ErrUnavailable):
		return http.StatusServiceUnavailable
	default:
		return http.StatusBadRequest
	}
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}

type apiError struct {
	Error  string         `json:"error"`
	Code   string         `json:"code"`
	Params map[string]any `json:"params,omitempty"`
}

func writeError(w http.ResponseWriter, status int, code, msg string, params map[string]any) {
	writeJSON(w, status, apiError{Error: msg, Code: code, Params: params})
}
