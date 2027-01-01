// Package apps asks the other kipit apps, server to server, as a person: with a pass kipitid signs for them and that app
// (client.Pass), on the app's /api/world/v1 routes.
package apps

import (
	"bytes"
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"maps"
	"net/http"
	"net/url"
	"slices"
	"sync"
	"time"

	"github.com/kipit-labs/kipitid/client"
	"github.com/kipit-labs/kipitid/social/spaces"

	"github.com/kipit-labs/kipitogether/internal/domain"
)

const (
	// readFor and writeFor are how long an app has to answer: a page shows without it, a write may be under way.
	readFor  = 2 * time.Second
	writeFor = 10 * time.Second
	// tellFor is how long one has to say which it is: short of readFor, so that one down doesn't take the others with it.
	tellFor = time.Second
	// appsFor is how long the apps an admin let this one call are kept.
	appsFor = time.Minute
	// maxBody is an answer's most: all the photos of a trip fit, a few hundred bytes each.
	maxBody = 4 << 20
	// uploadFor is how long a file may take to go through, on a phone's connection.
	uploadFor = 10 * time.Minute
	// watchFor is how long one may be read: a video paused goes on, a large one is downloaded.
	watchFor = 6 * time.Hour
)

// errNone is nothing to show: no such app here, or none the person may use.
var errNone = errors.New("no such app for them")

type Apps struct {
	client *client.Client
	// subject is the kipitid id of a person here.
	subject func(ctx context.Context, user string) (string, error)
	log     *slog.Logger
	http    *http.Client

	mu     sync.Mutex
	apps   []client.CallableApp
	readAt time.Time
	names  map[string]string // which app is at a URL, once it said
}

var (
	_ domain.MoneyApp  = (*Apps)(nil)
	_ domain.PapersApp = (*Apps)(nil)
	_ domain.HikesApp  = (*Apps)(nil)
	_ domain.PhotosApp = (*Apps)(nil)
	_ domain.WalksApp  = (*Apps)(nil)
)

func New(c *client.Client, subject func(ctx context.Context, user string) (string, error), log *slog.Logger) *Apps {
	// Never redirected: a pass is for the address kipitid gave.
	h := &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	return &Apps{client: c, subject: subject, log: log, http: h, names: map[string]string{}}
}

func (a *Apps) Money(ctx context.Context, as domain.Asker, space string) (*domain.Money, error) {
	var m struct {
		Space string `json:"space"`
		domain.Money
	}
	app, err := a.ask(ctx, "kipitspend", as, call{method: http.MethodGet, path: "/spaces/" + url.PathEscape(space) + "/money", out: &m})
	if errors.Is(err, errNone) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	m.URL = app.URL + "/spaces/" + url.PathEscape(m.Space)
	m.CanAdd = m.CanAdd && app.Write
	return &m.Money, nil
}

func (a *Apps) AddExpense(ctx context.Context, as domain.Asker, space string, e domain.Expense) error {
	raw, err := json.Marshal(e)
	if err != nil {
		return err
	}
	_, err = a.ask(ctx, "kipitspend", as, call{write: true, method: http.MethodPost, path: "/spaces/" + url.PathEscape(space) + "/expenses",
		kind: "application/json", in: bytes.NewReader(raw), within: writeFor, refused: domain.ErrExpense})
	if errors.Is(err, errNone) {
		return domain.ErrNotFound
	}
	return err
}

// call is a request to another app, on its world routes.
type call struct {
	write        bool
	method, path string
	kind         string       // of in
	in           io.Reader    // nil for none
	out          any          // where a 2xx answer goes, nil for nowhere
	file         *domain.File // where it goes as it comes: closing it ends the call
	part         string       // the Range asked of it
	within       time.Duration
	busy         error // what a 409 is, when not refused
	refused      error // what a 400 or a 409 is
}

// ask sends the app of that name a call as someone.
func (a *Apps) ask(ctx context.Context, name string, as domain.Asker, c call) (client.CallableApp, error) {
	app, err := a.askIt(ctx, name, as, c)
	if errors.Is(err, domain.ErrAppAway) {
		a.log.Warn("an app isn't answering", "app", name, "err", err)
		err = domain.Away(name)
	}
	return app, err
}

func (a *Apps) askIt(ctx context.Context, name string, as domain.Asker, c call) (client.CallableApp, error) {
	ctx, cancel := context.WithTimeout(ctx, cmp.Or(c.within, readFor))
	defer func() {
		if c.file == nil || c.file.ReadCloser == nil {
			cancel()
			return
		}
		c.file.ReadCloser = closing{c.file.ReadCloser, cancel}
	}()
	app, err := a.find(ctx, name)
	if err != nil {
		return app, err
	}
	token, err := a.pass(ctx, app, as, c.write)
	if err != nil {
		return app, err
	}
	status, err := a.send(ctx, app.URL+"/api/world/v1"+c.path, token, c)
	var big *http.MaxBytesError
	switch {
	case errors.As(err, &big) && c.refused != nil:
		return app, c.refused
	case err != nil:
		return app, away("no answer", err)
	case status >= 500:
		return app, fmt.Errorf("%w: status %d", domain.ErrAppAway, status)
	case status < 300:
		return app, nil
	case status == http.StatusNotFound: // or not there yet: it pulls the space from kipitid as this app does
		return app, errNone
	case status == http.StatusForbidden:
		return app, spaces.ErrRole
	case status == http.StatusConflict && c.busy != nil:
		return app, c.busy
	case (status == http.StatusBadRequest || status == http.StatusConflict) && c.refused != nil:
		return app, c.refused
	default:
		a.log.Warn("an app refused a pass", "app", name, "status", status)
		return app, errNone
	}
}

func (a *Apps) pass(ctx context.Context, app client.CallableApp, as domain.Asker, write bool) (string, error) {
	if as.SID == "" {
		return "", domain.ErrSignInAgain
	}
	subject, err := a.subject(ctx, as.User)
	if errors.Is(err, domain.ErrNotFound) {
		return "", domain.ErrSignInAgain
	}
	if err != nil {
		return "", err
	}
	p, err := a.client.Pass(ctx, client.PassRequest{Subject: subject, SID: as.SID, App: app.ID, Write: write})
	var refused *client.APIError
	switch {
	case err == nil:
		return p.Token, nil
	case errors.As(err, &refused) && refused.Code == "session_over":
		return "", domain.ErrSignInAgain
	case errors.As(err, &refused) && refused.Status < 500: // the admin says no, or the person may not use that app
		return "", errNone
	default:
		return "", away("kipitid gave no pass", err)
	}
}

// find is the app of that name among those kipitid lets this one call: each says which it is, as its client id is the
// operator's choice.
func (a *Apps) find(ctx context.Context, name string) (client.CallableApp, error) {
	apps, err := a.callable(ctx)
	a.mu.Lock()
	defer a.mu.Unlock()
	if err != nil {
		if !slices.Contains(slices.Collect(maps.Values(a.names)), name) {
			err = errNone // never seen here: nothing is missing
		}
		return client.CallableApp{}, err
	}
	for _, app := range apps {
		if a.names[app.URL] == name {
			return app, nil
		}
	}
	return client.CallableApp{}, errNone
}

func (a *Apps) callable(ctx context.Context) ([]client.CallableApp, error) {
	a.mu.Lock()
	apps, fresh := a.apps, time.Since(a.readAt) < appsFor
	a.mu.Unlock()
	if fresh {
		return apps, nil
	}
	apps, err := a.client.CallableApps(ctx)
	if refused := (*client.APIError)(nil); errors.As(err, &refused) && refused.Status == http.StatusNotFound {
		apps, err = nil, nil // a kipitid older than passes
	}
	if err != nil {
		return nil, away("kipitid didn't say which apps there are", err)
	}
	var wg sync.WaitGroup
	for _, app := range apps {
		a.mu.Lock()
		known := a.names[app.URL] != ""
		a.mu.Unlock()
		if known {
			continue
		}
		wg.Go(func() {
			var is struct{ App string }
			ctx, cancel := context.WithTimeout(ctx, tellFor)
			defer cancel()
			status, err := a.send(ctx, app.URL+"/api/world/v1/app", "", call{method: http.MethodGet, out: &is})
			if err != nil || status != http.StatusOK {
				a.log.Info("an app didn't say which it is", "app", app.Name, "status", status, "err", err)
				return
			}
			a.mu.Lock()
			defer a.mu.Unlock()
			a.names[app.URL] = is.App
		})
	}
	wg.Wait()
	a.mu.Lock()
	defer a.mu.Unlock()
	a.apps, a.readAt = apps, time.Now()
	return apps, nil
}

// send makes a call to a URL, and says its status.
func (a *Apps) send(ctx context.Context, to, token string, c call) (int, error) {
	r, err := http.NewRequestWithContext(ctx, c.method, to, c.in)
	if err != nil {
		return 0, err
	}
	if c.in != nil {
		r.Header.Set("Content-Type", c.kind)
	}
	if c.part != "" {
		r.Header.Set("Range", c.part)
	}
	if token != "" {
		r.Header.Set("Authorization", "Bearer "+token)
	}
	res, err := a.http.Do(r)
	if err != nil {
		return 0, err
	}
	if c.file != nil && res.StatusCode < 300 {
		*c.file = domain.File{ReadCloser: res.Body, Type: res.Header.Get("Content-Type"), Size: res.ContentLength, Range: res.Header.Get("Content-Range")}
		return res.StatusCode, nil
	}
	defer res.Body.Close()
	if c.out != nil && res.StatusCode < 300 {
		return res.StatusCode, json.NewDecoder(io.LimitReader(res.Body, maxBody)).Decode(c.out)
	}
	return res.StatusCode, nil
}

// closing is a body whose end is the call's too.
type closing struct {
	io.ReadCloser
	done func()
}

func (c closing) Close() error {
	defer c.done()
	return c.ReadCloser.Close()
}

func away(what string, err error) error {
	return fmt.Errorf("%w: %s: %w", domain.ErrAppAway, what, err)
}
