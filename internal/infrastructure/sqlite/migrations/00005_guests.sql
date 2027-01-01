-- +goose Up
-- People on a trip without an account, each behind a secret link of their own, kept hashed. made_at is the link's.
CREATE TABLE guests (
    id         TEXT PRIMARY KEY,
    trip_id    TEXT NOT NULL REFERENCES trips (id) ON DELETE CASCADE,
    name       TEXT NOT NULL,
    token_hash TEXT NOT NULL UNIQUE,
    made_at    TEXT NOT NULL,
    seen_at    TEXT,
    created_by TEXT REFERENCES users (id) ON DELETE SET NULL
) STRICT;
CREATE INDEX guests_trip ON guests (trip_id);
CREATE INDEX guests_created_by ON guests (created_by);

-- What they want, say and do, beside the members' (event_votes, poll_votes, todos.person_id): it goes with them.
CREATE TABLE guest_event_votes (
    event_id TEXT NOT NULL REFERENCES events (id) ON DELETE CASCADE,
    guest_id TEXT NOT NULL REFERENCES guests (id) ON DELETE CASCADE,
    PRIMARY KEY (event_id, guest_id)
) STRICT;
CREATE INDEX guest_event_votes_guest ON guest_event_votes (guest_id);

CREATE TABLE guest_poll_votes (
    option_id TEXT NOT NULL REFERENCES poll_options (id) ON DELETE CASCADE,
    guest_id  TEXT NOT NULL REFERENCES guests (id) ON DELETE CASCADE,
    answer    TEXT NOT NULL CHECK (answer IN ('yes', 'maybe', 'no')),
    PRIMARY KEY (option_id, guest_id)
) STRICT;
CREATE INDEX guest_poll_votes_guest ON guest_poll_votes (guest_id);

-- A to-do here has no person_id.
CREATE TABLE guest_todos (
    todo_id  TEXT PRIMARY KEY REFERENCES todos (id) ON DELETE CASCADE,
    guest_id TEXT NOT NULL REFERENCES guests (id) ON DELETE CASCADE
) STRICT;
CREATE INDEX guest_todos_guest ON guest_todos (guest_id);

-- +goose Down
DROP TABLE guest_todos;
DROP TABLE guest_poll_votes;
DROP TABLE guest_event_votes;
DROP TABLE guests;
