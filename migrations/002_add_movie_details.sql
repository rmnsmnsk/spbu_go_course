-- +goose Up

ALTER TABLE movies
    ADD COLUMN genre TEXT NULL,
    ADD COLUMN duration_minutes INTEGER NULL,
    ADD COLUMN wikidata_id TEXT NULL,
    ADD COLUMN poster_image_url TEXT NULL,
    ADD COLUMN ratings DOUBLE PRECISION NULL;

-- +goose Down

ALTER TABLE movies
    DROP COLUMN ratings,
    DROP COLUMN poster_image_url,
    DROP COLUMN wikidata_id,
    DROP COLUMN duration_minutes,
    DROP COLUMN genre;
