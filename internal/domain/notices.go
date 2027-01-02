package domain

// Types of notices: kipitworld has the words of each.
const (
	NoticePoll   = "poll"     // someone asks, or waits for an answer
	NoticeMoved  = "moved"    // an event's new day, time or place
	NoticeDue    = "todo_due" // their to-do is for tomorrow
	NoticeStarts = "starts"   // the trip starts tomorrow
)

// Notice is something the people of a trip are told of, and rung for.
type Notice struct {
	Type string
	// Group is the trip, Thing what it is about there, by its id, and Item which happening it was.
	Group, Thing, Item string
	// From is who did it, "" for the app itself.
	From string
	To   []string
	Name string
}

// Notices tells kipitid, which keeps everyone's notifications. Nothing waits for it, nor fails with it.
type Notices interface {
	Tell(n Notice)
	// Withdraw takes back what was told of thing.
	Withdraw(kind, thing string)
}
