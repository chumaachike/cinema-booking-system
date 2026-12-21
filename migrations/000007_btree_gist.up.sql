CREATE EXTENSION IF NOT EXISTS btree_gist;

ALTER TABLE screenings
ADD CONSTRAINT no_overlapping_screenings
EXCLUDE USING gist (
    auditorium_id WITH =,
    tstzrange(starts_at, ends_at, '[)') WITH &&
)
WHERE (status <> 'cancelled');