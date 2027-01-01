-- +goose Up
-- The hike an event is: a copy of the one its owner planned in kipitrek, as JSON, its track apart as only its own page
-- reads it. Gone with the event, and with its owner's account.
CREATE TABLE event_hikes (
    event_id TEXT PRIMARY KEY REFERENCES events (id) ON DELETE CASCADE,
    owner_id TEXT NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    hike     TEXT NOT NULL,
    track    TEXT NOT NULL
) STRICT;
CREATE INDEX event_hikes_owner ON event_hikes (owner_id);

-- +goose Down
DROP TABLE event_hikes;
