// Package kipitid gives domain.Notices the client module's.
package kipitid

import (
	"github.com/kipit-labs/kipitid/client"

	"github.com/kipit-labs/kipitrip/internal/domain"
)

// Notices is domain.Notices over the client module's.
type Notices struct{ *client.Notices }

func (n Notices) Tell(d domain.Notice) {
	n.Notices.Tell(client.Notice{Type: d.Type, Thing: d.Thing, Item: d.Item, From: d.From, Name: d.Name, SpaceID: d.Group, To: d.To, Ring: true})
}

func (n Notices) Withdraw(kind, thing string) {
	n.Notices.Withdraw(client.NoticeRef{Type: kind, Thing: thing})
}
