DROP TABLE IF EXISTS booking_items;
DROP TABLE IF EXISTS bookings;
DROP TABLE IF EXISTS reservation_items;

ALTER TABLE screening_seats
DROP CONSTRAINT IF EXISTS valid_hold_owner;

ALTER TABLE screening_seats
DROP CONSTRAINT IF EXISTS fk_screening_seat_reservation;

ALTER TABLE screening_seats
DROP COLUMN IF EXISTS reservation_id;

DROP TABLE IF EXISTS reservations;