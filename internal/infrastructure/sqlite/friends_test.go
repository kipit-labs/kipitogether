package sqlite

import (
	"errors"
	"testing"
	"time"

	"github.com/kipit-labs/kipitid/accounts"
	"github.com/kipit-labs/kipitid/client"
	"github.com/kipit-labs/kipitid/social"
	"github.com/kipit-labs/kipitid/social/socialtest"
)

func TestFriendships(t *testing.T) {
	socialtest.Run(t, func(t *testing.T) socialtest.Fixture {
		s := newStore(t)
		return socialtest.Fixture{Repo: s, NewPerson: func(name string, _ social.Visibility) string { return linked(t, s, name+"@b.c", name, name).ID }}
	})
}

// befriend makes a ask b, and b accept when accepted.
func befriend(t *testing.T, s *Store, a, b string, accepted bool) {
	t.Helper()
	if err := s.CreateFriendship(t.Context(), social.Friendship{RequesterID: a, AddresseeID: b, CreatedAt: time.Now()}); err != nil {
		t.Fatal(err)
	}
	if accepted {
		if err := s.AcceptFriendship(t.Context(), a, b, time.Now()); err != nil {
			t.Fatal(err)
		}
	}
}

func block(t *testing.T, s *Store, blocker, blocked string) {
	t.Helper()
	if err := s.CreateBlock(t.Context(), social.Block{BlockerID: blocker, BlockedID: blocked, CreatedAt: time.Now()}); err != nil {
		t.Fatal(err)
	}
}

// A link moves the friendships, blocks and picture of the person the sync made onto the account, whichever side asked.
func TestHandOverFriendships(t *testing.T) {
	ctx := t.Context()
	s := newStore(t)
	if err := s.People(idp).UpsertUser(ctx, client.User{Subject: "sub-ana", Name: "Ana K", Picture: "p1"}); err != nil {
		t.Fatal(err)
	}
	person, _ := bySubject(s, "sub-ana")
	bo, cy, ana := newOwner(t, s, "bo@b.c").ID, newOwner(t, s, "cy@b.c").ID, newOwner(t, s, "ana@b.c").ID
	befriend(t, s, person.ID, bo, true)
	befriend(t, s, cy, person.ID, false)
	di, ed := newOwner(t, s, "di@b.c").ID, newOwner(t, s, "ed@b.c").ID
	block(t, s, person.ID, di)
	block(t, s, ed, person.ID)
	block(t, s, ana, person.ID) // of oneself, once linked: none
	if err := s.HandOver(ctx, accounts.ExternalIdentity{UserID: ana, Issuer: idp, Subject: "sub-ana"}); err != nil {
		t.Fatal(err)
	}
	if f, err := s.GetFriendship(ctx, ana, bo); err != nil || !f.Accepted || f.RequesterID != ana {
		t.Errorf("with bo = %+v, %v", f, err)
	}
	if f, err := s.GetFriendship(ctx, ana, cy); err != nil || f.Accepted || f.RequesterID != cy || f.AddresseeID != ana {
		t.Errorf("with cy = %+v, %v", f, err)
	}
	if mine, theirs, err := s.BlocksBetween(ctx, ana, di); err != nil || !mine || theirs {
		t.Errorf("with di = %v, %v, %v", mine, theirs, err)
	}
	if mine, theirs, err := s.BlocksBetween(ctx, ana, ed); err != nil || mine || !theirs {
		t.Errorf("with ed = %v, %v, %v", mine, theirs, err)
	}
	if list, err := s.ListBlocks(ctx, ana); err != nil || len(list) != 1 {
		t.Errorf("ana blocked %+v, %v", list, err)
	}
	if u, err := s.GetUser(ctx, ana); err != nil || u.Picture != "p1" || u.AvatarID != "sub-ana" {
		t.Errorf("ana's picture and avatar = %q, %q, %v", u.Picture, u.AvatarID, err)
	}
}

// Leaving kipitogether keeps the friendships, blocks and picture: they are kipitid's, and the person stays in its world.
func TestLeaveUserKeepsFriendships(t *testing.T) {
	ctx := t.Context()
	s := newStore(t)
	ana, bo := linked(t, s, "ana@b.c", "Ana", "sub-ana"), linked(t, s, "bo@b.c", "Bo", "sub-bo")
	befriend(t, s, ana.ID, bo.ID, true)
	cy := linked(t, s, "cy@b.c", "Cy", "sub-cy")
	block(t, s, cy.ID, ana.ID)
	if err := s.People(idp).UpsertUser(ctx, client.User{Subject: "sub-ana", Name: "Ana", Picture: "p1"}); err != nil {
		t.Fatal(err)
	}
	if err := s.LeaveUser(ctx, ana.ID); err != nil {
		t.Fatal(err)
	}
	if f, err := s.GetFriendship(ctx, bo.ID, ana.ID); err != nil || !f.Accepted {
		t.Errorf("friendship = %+v, %v", f, err)
	}
	if blocked, _, err := s.BlocksBetween(ctx, cy.ID, ana.ID); err != nil || !blocked {
		t.Errorf("cy's block = %v, %v", blocked, err)
	}
	if u, err := s.GetUser(ctx, ana.ID); err != nil || u.Picture != "p1" || u.AvatarID != "sub-ana" {
		t.Errorf("picture and avatar = %q, %q, %v", u.Picture, u.AvatarID, err)
	}
	if err := s.People(idp).DeleteUser(ctx, "sub-ana"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.GetFriendship(ctx, bo.ID, ana.ID); !errors.Is(err, social.ErrNotFound) {
		t.Errorf("after the deletion: %v", err)
	}
}
