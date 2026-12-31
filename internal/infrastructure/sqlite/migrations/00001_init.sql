-- +goose Up
-- The accounts module's tables (kipitid/accounts), as the other kipit apps keep them.
CREATE TABLE users (
    id                TEXT PRIMARY KEY,
    -- NULL for a person a provider's sync makes, who never signed in.
    email             TEXT UNIQUE,
    email_verified_at TEXT,
    name              TEXT NOT NULL DEFAULT '',
    username          TEXT,
    password_hash     TEXT NOT NULL,
    -- '' until picked: the app follows the browser.
    language          TEXT NOT NULL DEFAULT '' CHECK (language IN ('', 'en', 'fr')),
    banned_at         TEXT,
    ban_reason        TEXT NOT NULL DEFAULT '',
    totp_secret       TEXT NOT NULL DEFAULT '',
    totp_step         INTEGER NOT NULL DEFAULT 0,
    -- The home provider made or linked the account: it owes kipitid a link, should the provider be kipitid.
    link_owed         INTEGER NOT NULL DEFAULT 0 CHECK (link_owed IN (0, 1)),
    -- kipitid's last sign-out everywhere of the user (NULL for none) and its ban, from its sync: the sign-ins it made
    -- before either start no session here.
    sessions_revoked_at TEXT,
    kipitid_banned    INTEGER NOT NULL DEFAULT 0 CHECK (kipitid_banned IN (0, 1)),
    created_at        TEXT NOT NULL,
    -- The version of the person's picture at kipitid, '' for none.
    picture           TEXT NOT NULL DEFAULT '',
    -- The person's id (subject) at kipitid, '' for none: their generated avatar is drawn from it, the same in every app.
    avatar_id         TEXT NOT NULL DEFAULT ''
) STRICT;

CREATE UNIQUE INDEX users_username ON users (username) WHERE username IS NOT NULL;

-- A username stays with the account that held it, after a rename or its deletion too.
CREATE TABLE usernames (
    name       TEXT PRIMARY KEY,
    user_id    TEXT NOT NULL,
    claimed_at TEXT NOT NULL
) STRICT;

CREATE TABLE user_groups (
    user_id     TEXT NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    name        TEXT NOT NULL,
    -- The home provider made this admin: it may take it away again.
    by_provider INTEGER NOT NULL DEFAULT 0 CHECK (by_provider IN (0, 1)),
    PRIMARY KEY (user_id, name)
) STRICT;

CREATE TABLE sessions (
    id           TEXT PRIMARY KEY,
    token_hash   TEXT NOT NULL UNIQUE,
    user_id      TEXT NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    user_agent   TEXT NOT NULL DEFAULT '',
    ip           TEXT NOT NULL DEFAULT '',
    created_at   TEXT NOT NULL,
    last_used_at TEXT NOT NULL,
    expires_at   TEXT NOT NULL,
    amr          TEXT NOT NULL DEFAULT '',
    mfa_at       TEXT,
    confirmed_at TEXT,
    id_token     TEXT NOT NULL DEFAULT '',
    sid          TEXT NOT NULL DEFAULT '',
    admin        INTEGER NOT NULL DEFAULT 0 CHECK (admin IN (0, 1))
) STRICT;

CREATE INDEX sessions_user_id ON sessions (user_id);

-- The instance's sign-up invites, not a trip's.
CREATE TABLE invites (
    id         TEXT PRIMARY KEY,
    token_hash TEXT NOT NULL UNIQUE,
    email      TEXT NOT NULL,
    created_by TEXT NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    created_at TEXT NOT NULL,
    expires_at TEXT NOT NULL,
    used_at    TEXT,
    emailed    INTEGER NOT NULL DEFAULT 0,
    opened_at  TEXT
) STRICT;

CREATE TABLE signups (
    token_hash    TEXT PRIMARY KEY,
    email         TEXT NOT NULL UNIQUE,
    name          TEXT NOT NULL,
    username      TEXT NOT NULL DEFAULT '',
    password_hash TEXT NOT NULL,
    created_at    TEXT NOT NULL,
    expires_at    TEXT NOT NULL
) STRICT;

CREATE TABLE password_resets (
    token_hash TEXT PRIMARY KEY,
    user_id    TEXT NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    created_at TEXT NOT NULL,
    expires_at TEXT NOT NULL,
    recovery   INTEGER NOT NULL DEFAULT 0
) STRICT;

CREATE INDEX password_resets_user ON password_resets (user_id);

CREATE TABLE passkeys (
    id            TEXT PRIMARY KEY,
    user_id       TEXT NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    name          TEXT NOT NULL,
    credential_id TEXT NOT NULL UNIQUE,
    credential    TEXT NOT NULL,
    synced        INTEGER NOT NULL DEFAULT 0,
    created_at    TEXT NOT NULL,
    last_used_at  TEXT
) STRICT;

CREATE INDEX passkeys_user ON passkeys (user_id);

CREATE TABLE recovery_codes (
    user_id   TEXT NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    code_hash TEXT NOT NULL,
    PRIMARY KEY (user_id, code_hash)
) STRICT;

CREATE TABLE identities (
    id           TEXT PRIMARY KEY,
    user_id      TEXT NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    issuer       TEXT NOT NULL,
    subject      TEXT NOT NULL,
    -- What the provider last said, for the person to tell their identities apart; never trusted.
    email        TEXT NOT NULL DEFAULT '',
    created_at   TEXT NOT NULL,
    last_used_at TEXT,
    UNIQUE (issuer, subject)
) STRICT;

CREATE INDEX identities_user_id ON identities (user_id);

-- Keeps the email, not the account: it outlives a deletion.
CREATE TABLE audit_events (
    id         TEXT PRIMARY KEY,
    at         TEXT NOT NULL,
    kind       TEXT NOT NULL,
    email      TEXT NOT NULL DEFAULT '',
    actor      TEXT NOT NULL DEFAULT '',
    ip         TEXT NOT NULL DEFAULT '',
    net        TEXT NOT NULL DEFAULT '',
    user_agent TEXT NOT NULL DEFAULT '',
    detail     TEXT NOT NULL DEFAULT ''
) STRICT;

CREATE INDEX audit_events_email_kind_at ON audit_events (email, kind, at);
CREATE INDEX audit_events_kind ON audit_events (kind, id);
CREATE INDEX audit_events_net ON audit_events (net, id);
CREATE INDEX audit_events_email_nocase ON audit_events (email COLLATE NOCASE, id);
CREATE INDEX audit_events_actor_nocase ON audit_events (actor COLLATE NOCASE, id);

-- The server's own values, such as the key signing device cookies and kipitid's sync cursor.
CREATE TABLE settings (
    key   TEXT PRIMARY KEY,
    value TEXT NOT NULL
) STRICT;

-- kipitid's friendships, as its sync brings them: one row per pair, the lower id first. Pending until accepted_at.
CREATE TABLE friendships (
    user_a       TEXT NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    user_b       TEXT NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    requested_by TEXT NOT NULL CHECK (requested_by IN (user_a, user_b)),
    created_at   TEXT NOT NULL,
    accepted_at  TEXT,
    PRIMARY KEY (user_a, user_b),
    CHECK (user_a < user_b)
) STRICT;
CREATE INDEX friendships_user_b ON friendships (user_b);

-- Who blocked whom, as kipitid's sync brings it.
CREATE TABLE blocks (
    blocker_id TEXT NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    blocked_id TEXT NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    created_at TEXT NOT NULL,
    PRIMARY KEY (blocker_id, blocked_id)
) STRICT;
CREATE INDEX blocks_blocked ON blocks (blocked_id);

-- The shared spaces: kipitid's (kipitid_space) and the app's own. Only those of kind trip are shown.
CREATE TABLE trips (
    id            TEXT PRIMARY KEY,
    kipitid_space TEXT UNIQUE,
    name          TEXT NOT NULL,
    kind          TEXT NOT NULL CHECK (kind IN ('couple', 'flat', 'trip', 'other')),
    -- The first and last day, YYYY-MM-DD, both '' without dates.
    starts        TEXT NOT NULL DEFAULT '',
    ends          TEXT NOT NULL DEFAULT '',
    archived_at   TEXT,
    -- IANA name; '' until someone says.
    time_zone     TEXT NOT NULL DEFAULT '',
    -- The first day its members were told is tomorrow.
    reminded_for  TEXT NOT NULL DEFAULT ''
) STRICT;

-- position: who joined first is first.
CREATE TABLE trip_members (
    trip_id  TEXT NOT NULL REFERENCES trips (id) ON DELETE CASCADE,
    user_id  TEXT NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    role     TEXT NOT NULL CHECK (role IN ('owner', 'editor', 'viewer')),
    position INTEGER NOT NULL,
    PRIMARY KEY (trip_id, user_id)
) STRICT;
CREATE INDEX trip_members_user ON trip_members (user_id);

-- However a member's account goes, a trip of the app's own is left to the first editor, else the first viewer, and goes
-- with its last member. kipitid does it for its own.
-- +goose StatementBegin
CREATE TRIGGER trip_members_left AFTER DELETE ON trip_members
WHEN (SELECT kipitid_space IS NULL FROM trips WHERE id = old.trip_id) BEGIN
    DELETE FROM trips WHERE id = old.trip_id AND NOT EXISTS (SELECT 1 FROM trip_members WHERE trip_id = old.trip_id);
    UPDATE trip_members SET role = 'owner' WHERE trip_id = old.trip_id
        AND NOT EXISTS (SELECT 1 FROM trip_members WHERE trip_id = old.trip_id AND role = 'owner')
        AND user_id = (SELECT user_id FROM trip_members WHERE trip_id = old.trip_id
            ORDER BY CASE role WHEN 'editor' THEN 0 ELSE 1 END, position LIMIT 1);
END;
-- +goose StatementEnd

-- day 0 is an idea, not on a day yet; else the trip's first day is 1, whatever its dates. Times are the clock on the wall
-- (09:00) in the trip's zone, '' for none.
CREATE TABLE events (
    id       TEXT PRIMARY KEY,
    trip_id  TEXT NOT NULL REFERENCES trips (id) ON DELETE CASCADE,
    day      INTEGER NOT NULL,
    position INTEGER NOT NULL,
    title    TEXT NOT NULL,
    note     TEXT NOT NULL,
    place    TEXT NOT NULL,
    starts   TEXT NOT NULL,
    ends     TEXT NOT NULL,
    version  INTEGER NOT NULL
) STRICT;
CREATE INDEX events_trip ON events (trip_id, day, position);

CREATE TABLE event_votes (
    event_id TEXT NOT NULL REFERENCES events (id) ON DELETE CASCADE,
    user_id  TEXT NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    PRIMARY KEY (event_id, user_id)
) STRICT;
CREATE INDEX event_votes_user ON event_votes (user_id);

CREATE TABLE todos (
    id           TEXT PRIMARY KEY,
    trip_id      TEXT NOT NULL REFERENCES trips (id) ON DELETE CASCADE,
    text         TEXT NOT NULL,
    person_id    TEXT REFERENCES users (id) ON DELETE SET NULL,
    due          TEXT NOT NULL,
    done         INTEGER NOT NULL DEFAULT 0 CHECK (done IN (0, 1)),
    version      INTEGER NOT NULL,
    -- The due day its person was told is tomorrow.
    reminded_for TEXT NOT NULL DEFAULT ''
) STRICT;
CREATE INDEX todos_trip ON todos (trip_id);
CREATE INDEX todos_person ON todos (person_id);

-- dates: its options are ranges of days, one of them chosen when it closes. Else its only option is the question.
CREATE TABLE polls (
    id         TEXT PRIMARY KEY,
    trip_id    TEXT NOT NULL REFERENCES trips (id) ON DELETE CASCADE,
    question   TEXT NOT NULL,
    dates      INTEGER NOT NULL CHECK (dates IN (0, 1)),
    created_by TEXT REFERENCES users (id) ON DELETE SET NULL,
    closed     INTEGER NOT NULL DEFAULT 0 CHECK (closed IN (0, 1)),
    chosen     TEXT NOT NULL DEFAULT '',
    nudged_at  TEXT
) STRICT;
CREATE INDEX polls_trip ON polls (trip_id);
CREATE INDEX polls_created_by ON polls (created_by);

CREATE TABLE poll_options (
    id       TEXT PRIMARY KEY,
    poll_id  TEXT NOT NULL REFERENCES polls (id) ON DELETE CASCADE,
    position INTEGER NOT NULL,
    starts   TEXT NOT NULL,
    ends     TEXT NOT NULL
) STRICT;
CREATE INDEX poll_options_poll ON poll_options (poll_id);

CREATE TABLE poll_votes (
    option_id TEXT NOT NULL REFERENCES poll_options (id) ON DELETE CASCADE,
    user_id   TEXT NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    answer    TEXT NOT NULL CHECK (answer IN ('yes', 'maybe', 'no')),
    PRIMARY KEY (option_id, user_id)
) STRICT;
CREATE INDEX poll_votes_user ON poll_votes (user_id);

-- Browsers that receive a user's push notifications; p256dh and auth are the keys the browser decrypts with. An endpoint is
-- one browser: it moves to whoever signs in on it.
CREATE TABLE push_subscriptions (
    id         TEXT PRIMARY KEY,
    user_id    TEXT NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    name       TEXT NOT NULL,
    endpoint   TEXT NOT NULL UNIQUE,
    p256dh     TEXT NOT NULL,
    auth       TEXT NOT NULL,
    created_at TEXT NOT NULL
) STRICT;
CREATE INDEX push_subscriptions_user ON push_subscriptions (user_id);

-- The secret in each person's calendar link: whoever has the link reads their trips.
CREATE TABLE calendar_links (
    user_id TEXT PRIMARY KEY REFERENCES users (id) ON DELETE CASCADE,
    token   TEXT NOT NULL UNIQUE
) STRICT;

-- +goose Down
DROP TABLE calendar_links;
DROP TABLE push_subscriptions;
DROP TABLE poll_votes;
DROP TABLE poll_options;
DROP TABLE polls;
DROP TABLE todos;
DROP TABLE event_votes;
DROP TABLE events;
DROP TABLE trip_members;
DROP TABLE trips;
DROP TABLE blocks;
DROP TABLE friendships;
DROP TABLE settings;
DROP TABLE audit_events;
DROP TABLE identities;
DROP TABLE recovery_codes;
DROP TABLE passkeys;
DROP TABLE password_resets;
DROP TABLE signups;
DROP TABLE invites;
DROP TABLE sessions;
DROP TABLE user_groups;
DROP TABLE usernames;
DROP TABLE users;
