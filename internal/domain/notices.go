package domain

// Notice is something a person did in a shared space of kipitid's, which the others in it are told of there.
type Notice struct {
	Type string
	// Space is kipitid's id of it, Thing what it is about there, the space itself when "", and Item which happening it was.
	Space, Thing, Item string
	From               string
	// To are those told, everyone in the space when none.
	To   []string
	Name string
}

// Notices tells kipitid, which keeps everyone's notifications. Nothing waits for it, nor fails with it; nil without one.
type Notices interface {
	// Tell tells those of n, and rings those who turned that on in kipitid's screens. rest gets those of n.To, when some are
	// left, for this app to ring.
	Tell(n Notice, rest func(to []string))
	// Withdraw takes back what was told of item.
	Withdraw(kind, item string)
}
