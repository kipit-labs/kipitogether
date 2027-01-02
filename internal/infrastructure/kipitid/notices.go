package kipitid

import (
	"cmp"

	"github.com/kipit-labs/kipitid/client"

	"github.com/kipit-labs/kipitrip/internal/domain"
)

// Notices is domain.Notices over the client module's.
type Notices struct{ *client.Notices }

func (n Notices) Tell(d domain.Notice, rest func([]string)) {
	n.TellOr(client.Notice{Type: d.Type, Thing: cmp.Or(d.Thing, d.Space), Item: d.Item, From: d.From, Name: d.Name,
		SpaceID: d.Space, To: d.To, Ring: true}, rest)
}

func (n Notices) Withdraw(kind, item string) {
	n.Notices.Withdraw(client.NoticeRef{Type: kind, Item: item})
}
