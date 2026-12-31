package push

import (
	"context"
	"testing"

	"github.com/kipit-labs/kipitogether/internal/domain"
)

func sub(endpoint string) Subscription {
	var s Subscription
	s.Name, s.Endpoint, s.Keys.P256dh, s.Keys.Auth = "Safari on iOS", endpoint, testKey, testAuth
	return s
}

// The key pair is made once, kept, and handed to browsers.
func TestDevices(t *testing.T) {
	ctx := context.Background()
	e := newEnv()
	d, err := e.Devices(ctx, e.ana)
	if err != nil || d.PublicKey != "pub" || d.Devices == nil || len(d.Devices) != 0 {
		t.Fatalf("devices = %+v, %v", d, err)
	}
	if err := e.Subscribe(ctx, e.ana, sub("https://web.push.apple.com/a")); err != nil {
		t.Fatal(err)
	}
	d, _ = e.Devices(ctx, e.ana)
	if len(d.Devices) != 1 || d.Devices[0].Name != "Safari on iOS" || e.sender.keys != 1 || e.settings[vapidSetting] == "" {
		t.Errorf("devices = %+v, keys made %d times", d, e.sender.keys)
	}
	// A restart reads the kept pair.
	again := newEnv()
	again.settings[vapidSetting] = e.settings[vapidSetting]
	if d, _ := again.Devices(ctx, e.ana); d.PublicKey != "pub" || again.sender.keys != 0 {
		t.Errorf("after restart: %+v, made %d", d, again.sender.keys)
	}
}

func TestSubscribe(t *testing.T) {
	ctx := context.Background()
	e := newEnv()
	for _, bad := range []Subscription{sub("https://evil.example/x"), sub("http://fcm.googleapis.com/x"), {Endpoint: "https://fcm.googleapis.com/x"}} {
		if err := e.Subscribe(ctx, e.ana, bad); !domain.IsKind(err, domain.ErrPushEndpoint) {
			t.Errorf("%+v: %v", bad, err)
		}
	}
	long := sub("https://fcm.googleapis.com/x")
	long.Name = string(make([]rune, 300))
	if err := e.Subscribe(ctx, e.ana, long); err != nil || len([]rune(e.subs.list[0].Name)) != maxDeviceName {
		t.Errorf("long name: %v", err)
	}
	if err := e.Unsubscribe(ctx, e.bo, "https://fcm.googleapis.com/x"); err != nil || len(e.subs.list) != 1 {
		t.Error("Bo unsubscribed Ana's browser")
	}
	_ = e.Unsubscribe(ctx, e.ana, "https://fcm.googleapis.com/x")
	if len(e.subs.list) != 0 {
		t.Error("not unsubscribed")
	}
}

// Notifications go to every browser of each person, in their language; a gone browser is forgotten, a failing one kept, and
// someone banned gets none.
func TestNotify(t *testing.T) {
	ctx := context.Background()
	e := newEnv()
	phone, laptop := "https://web.push.apple.com/phone", "https://fcm.googleapis.com/laptop"
	_ = e.Subscribe(ctx, e.bo, sub(phone))
	_ = e.Subscribe(ctx, e.bo, sub(laptop))
	_ = e.Subscribe(ctx, e.ana, sub("https://fcm.googleapis.com/ana"))
	trip := domain.Trip{ID: "t1", Name: "Belledonne", Starts: "2027-06-11"}
	dinner := domain.Event{ID: "e1", Day: 2, Title: "Dîner", Starts: "20:30", Place: "Le Rivier"}

	e.Changed(ctx, trip, dinner, []string{"bo", "ana", "nobody"})
	if len(e.sender.sent) != 3 || e.sender.sent[0].m != (domain.PushMessage{Title: "Changement : Dîner", Body: "sam. 12 juin, 20 h 30, Le Rivier", URL: "/trips/t1/plan", Tag: "event-e1"}) ||
		e.sender.sent[2].m.Body != "Sat 12 June, 20:30, Le Rivier" {
		t.Fatalf("sent = %+v", e.sender.sent)
	}
	e.sender.sent = nil
	trip.Starts = ""
	e.Changed(ctx, trip, domain.Event{ID: "e1", Day: 2, Title: "Dîner"}, []string{"ana"})
	if len(e.sender.sent) != 1 || e.sender.sent[0].m.Body != "Day 2" {
		t.Errorf("without dates = %+v", e.sender.sent)
	}

	e.sender.sent, e.sender.gone[phone], e.sender.broken[laptop] = nil, true, true
	e.Nudge(ctx, e.ana, trip, domain.Poll{ID: "p1", Question: "Quand ?"}, []string{"bo"})
	if ds, _ := e.Devices(ctx, e.bo); len(ds.Devices) != 1 || ds.Devices[0].Endpoint != laptop {
		t.Errorf("devices after gone and broken = %+v", ds.Devices)
	}

	banned := e.ana
	banned.KipitidBanned = true
	e.users = fakeUsers{byID: map[string]domain.User{"ana": banned}}
	e.Changed(ctx, trip, dinner, []string{"ana"})
	if len(e.sender.sent) != 0 {
		t.Errorf("told someone banned: %+v", e.sender.sent)
	}
}
