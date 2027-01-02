-- +goose NO TRANSACTION
-- +goose Up
-- A trip is a group of kipitid's, by its id there since 00008 (adopt.go): who is in one, and whether it goes, is kipitid's
-- to say alone. The app holds those of every kind, and shows the trips.
-- kipitid_space is UNIQUE, which only making the table again drops; with the foreign keys on, that would empty the others.
PRAGMA foreign_keys = OFF;
BEGIN;
DROP TRIGGER trip_members_left;
DROP TABLE settings;

CREATE TABLE new_trips (
    id           TEXT PRIMARY KEY,
    name         TEXT NOT NULL,
    kind         TEXT NOT NULL CHECK (kind IN ('couple', 'flat', 'trip', 'other')),
    -- The first and last day, YYYY-MM-DD, both '' without dates.
    starts       TEXT NOT NULL DEFAULT '',
    ends         TEXT NOT NULL DEFAULT '',
    archived_at  TEXT,
    -- IANA name; '' until someone says.
    time_zone    TEXT NOT NULL DEFAULT '',
    -- The first day its members were told is tomorrow.
    reminded_for TEXT NOT NULL DEFAULT ''
) STRICT;
INSERT INTO new_trips SELECT id, name, kind, starts, ends, archived_at, time_zone, reminded_for FROM trips;
DROP TABLE trips;
ALTER TABLE new_trips RENAME TO trips;

ALTER TABLE trips RENAME TO groups;
ALTER TABLE trip_members RENAME TO group_members;
ALTER TABLE trip_walks RENAME TO group_walks;
ALTER TABLE group_members RENAME COLUMN trip_id TO group_id;
ALTER TABLE group_walks RENAME COLUMN trip_id TO group_id;
ALTER TABLE events RENAME COLUMN trip_id TO group_id;
ALTER TABLE todos RENAME COLUMN trip_id TO group_id;
ALTER TABLE polls RENAME COLUMN trip_id TO group_id;
ALTER TABLE guests RENAME COLUMN trip_id TO group_id;
ALTER TABLE packing RENAME COLUMN trip_id TO group_id;
ALTER TABLE photo_clocks RENAME COLUMN trip_id TO group_id;
-- They were kipitid's ids already.
ALTER TABLE photo_clocks RENAME COLUMN kipitid TO user_id;
COMMIT;
PRAGMA foreign_keys = ON;

-- +goose Down
-- The accounts are gone: go back with the snapshot taken before (README, "Upgrading from 0.x").
SELECT * FROM groups_cannot_be_undone;
