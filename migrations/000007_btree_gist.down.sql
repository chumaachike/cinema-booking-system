ALTER TABLE screenings
DROP CONSTRAINT IF EXISTS no_overlapping_screenings;

DROP EXTENSION IF EXISTS btree_gist;