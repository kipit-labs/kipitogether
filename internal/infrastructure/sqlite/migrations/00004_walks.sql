-- +goose Up
-- The hikes its members recorded that they show the trip: copies of kipitrek's, as JSON, the track apart as only its own
-- page reads it. They say where someone was and when: gone with the trip, and once their owner is no longer in it.
CREATE TABLE trip_walks (
    trip_id  TEXT NOT NULL,
    walk_id  TEXT NOT NULL,
    owner_id TEXT NOT NULL,
    walk     TEXT NOT NULL,
    track    TEXT NOT NULL,
    PRIMARY KEY (trip_id, walk_id),
    FOREIGN KEY (trip_id, owner_id) REFERENCES trip_members (trip_id, user_id) ON DELETE CASCADE
) STRICT;
CREATE INDEX trip_walks_owner ON trip_walks (trip_id, owner_id);

-- How far off a person's camera was on a trip: what to add to the times of their photos.
CREATE TABLE photo_clocks (
    trip_id TEXT NOT NULL REFERENCES trips (id) ON DELETE CASCADE,
    -- Their id at kipitid, which kipitdocs knows them by.
    kipitid TEXT NOT NULL,
    minutes INTEGER NOT NULL,
    PRIMARY KEY (trip_id, kipitid)
) STRICT;

-- +goose Down
DROP TABLE photo_clocks;
DROP TABLE trip_walks;
