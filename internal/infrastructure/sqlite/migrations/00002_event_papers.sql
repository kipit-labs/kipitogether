-- +goose Up
-- The ticket an event was made from, by its id in kipitdocs, '' for none.
ALTER TABLE events ADD COLUMN paper TEXT NOT NULL DEFAULT '';
