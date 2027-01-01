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
	worldPoll  = "GET /api/world/v1/trips/{trip}/polls/{id}"
	// worldAnswer is the only one that changes anything: an admin lets each app, in kipitid.
	worldAnswer = "PUT /api/world/v1/trips/{trip}/polls/{id}/answers"
)

func (a *API) mountWorld(mux *http.ServeMux, s Services) {
	mux.HandleFunc(worldApp, func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{"app": "kipitogether"})
	})
	mux.HandleFunc(worldTrips, a.asPerson(s, false, func(_ http.ResponseWriter, r *http.Request, me string) (any, error) {
		return s.Cards.List(r.Context(), me)
	}))
	mux.HandleFunc(worldTrip, a.asPerson(s, false, func(_ http.ResponseWriter, r *http.Request, me string) (any, error) {
		return s.Cards.Trip(r.Context(), me, r.PathValue("trip"))
	}))
	mux.HandleFunc(worldHike, a.asPerson(s, false, func(_ http.ResponseWriter, r *http.Request, me string) (any, error) {
		return s.Cards.Hike(r.Context(), me, r.PathValue("trip"), r.PathValue("id"))
	}))
	mux.HandleFunc(worldPoll, a.asPerson(s, false, func(_ http.ResponseWriter, r *http.Request, me string) (any, error) {
		return s.Cards.Poll(r.Context(), me, r.PathValue("trip"), r.PathValue("id"))
	}))
	mux.HandleFunc(worldAnswer, a.asPerson(s, true, func(w http.ResponseWriter, r *http.Request, me string) (any, error) {
		in, err := body[map[string]domain.Answer](w, r)
		if err != nil {
			return nil, err
		}
		return nil, s.Plan.Answer(r.Context(), me, r.PathValue("trip"), r.PathValue("id"), in)
	}))
}

// asPerson answers what do gives (nil for nothing) as the person of the request's pass, by their id here: one that lets its
// app change things when write. What they may see and do is the trip's rules, as for their own requests.
func (a *API) asPerson(s Services, write bool, do func(w http.ResponseWriter, r *http.Request, me string) (any, error)) http.HandlerFunc {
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
		if write && !p.Write {
			// No code of the catalogs': only an app's server reads it.
			writeError(w, http.StatusForbidden, "read_only_pass", "this pass is to read only", nil)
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
		v, err := do(w, r, u.ID)
		status := http.StatusOK
		if v == nil {
			status = http.StatusNoContent
		}
		a.reply(w, status, v, err)
	}
}
