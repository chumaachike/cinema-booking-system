DROP TABLE IF EXISTS booking_items;
DROP TABLE IF EXISTS bookings;
DROP TABLE IF EXISTS reservation_items;
DROP TABLE IF EXISTS reservations;

ALTER TABLE screening_seats
DROP CONSTRAINT IF EXISTS uq_screening_seat_screening;