DROP TABLE IF EXISTS screening_seats;

DROP INDEX IF EXISTS idx_screenings_movie_starts_at;

DROP INDEX IF EXISTS idx_screenings_auditorium_starts_at;

ALTER TABLE seats
DROP CONSTRAINT IF EXISTS seats_id_auditorium_unique;