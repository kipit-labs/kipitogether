-- +goose Up
-- What to bring: shared is one for the group, brought by a person or a guest, or nobody yet; else everyone brings their own.
CREATE TABLE packing (
    id        TEXT PRIMARY KEY,
    trip_id   TEXT NOT NULL REFERENCES trips (id) ON DELETE CASCADE,
    text      TEXT NOT NULL,
    shared    INTEGER NOT NULL CHECK (shared IN (0, 1)),
    person_id TEXT REFERENCES users (id) ON DELETE SET NULL,
    guest_id  TEXT REFERENCES guests (id) ON DELETE SET NULL
) STRICT;
CREATE INDEX packing_trip ON packing (trip_id);
CREATE INDEX packing_person ON packing (person_id);
CREATE INDEX packing_guest ON packing (guest_id);

-- Who has it in their bag: of what is shared, only who brings it.
CREATE TABLE packed (
    thing_id TEXT NOT NULL REFERENCES packing (id) ON DELETE CASCADE,
    user_id  TEXT NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    PRIMARY KEY (thing_id, user_id)
) STRICT;
CREATE INDEX packed_user ON packed (user_id);

CREATE TABLE guest_packed (
    thing_id TEXT NOT NULL REFERENCES packing (id) ON DELETE CASCADE,
    guest_id TEXT NOT NULL REFERENCES guests (id) ON DELETE CASCADE,
    PRIMARY KEY (thing_id, guest_id)
) STRICT;
CREATE INDEX guest_packed_guest ON guest_packed (guest_id);

-- +goose Down
DROP TABLE guest_packed;
DROP TABLE packed;
DROP TABLE packing;
