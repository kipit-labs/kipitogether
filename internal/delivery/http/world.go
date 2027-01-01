package http

import (
	"errors"
	"net/http"
	"strings"

	"github.com/kipit-labs/kipitid/accounts"
	"github.com/kipit-labs/kipitid/client"

	"github.com/kipit-labs/kipitogether/internal/domain"
)

// The routes other kipit apps call, server to server, as a person: a pass kipitid signed for them is the credential
// (client.VerifyPass), a session is none. Other apps rely on them: add to them, don't change them.
const (
	// worldApp says which app this is, to one that knows only its client id, which the operator picked.
	worldApp   = "GET /api/world/v1/app"
	worldTrips = "GET /api/world/v1/trips"
	worldTrip  = "GET /api/world/v1/trips/{trip}"
	worldHike  = "GET /api/world/v1/trips/{trip}/hikes/{id}"
)

func (a *API) mountWorld(mux *http.ServeMux, s Services) {
	mux.HandleFunc(worldApp, func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{"app": "kipitogether"})
	})
	mux.HandleFunc(worldTrips, a.asPerson(s, func(r *http.Request, me string) (any, error) {
		return s.Cards.List(r.Context(), me)
	}))
	mux.HandleFunc(worldTrip, a.asPerson(s, func(r *http.Request, me string) (any, error) {
		return s.Cards.Trip(r.Context(), me, r.PathValue("trip"))
	}))
	mux.HandleFunc(worldHike, a.asPerson(s, func(r *http.Request, me string) (any, error) {
		return s.Cards.Hike(r.Context(), me, r.PathValue("trip"), r.PathValue("id"))
	}))
}

// asPerson answers what get reads as the person of the request's pass, by their id here: what they may see is the trip's
// rules, as for their own requests.
func (a *API) asPerson(s Services, get func(r *http.Request, me string) (any, error)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		token, _ := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
		p, err := a.oidc.VerifyPass(r.Context(), token)
		if errors.Is(err, client.ErrRefused) {
			err = domain.ErrUnauthorized
		}
		if err != nil {
			a.fail(w, err)
			return
		}
		u, err := s.Person(r.Context(), p.Subject)
		if domain.IsKind(err, domain.ErrNotFound) || err == nil && (u.BannedAt != nil || u.KipitidBanned) {
			err = accounts.ErrSignedOut
		}
		if err != nil {
			a.fail(w, err)
			return
		}
		v, err := get(r, u.ID)
		a.reply(w, http.StatusOK, v, err)
	}
}
