-- List cinemas by city
CREATE INDEX idx_cinemas_city
ON cinemas(city);

-- Find scheduled screenings
CREATE INDEX idx_screenings_scheduled_start
ON screenings(starts_at)
WHERE status = 'scheduled';

-- Find a user's reservations
CREATE INDEX idx_reservations_user
ON reservations(user_id, created_at DESC);

-- Find expired reservations
CREATE INDEX idx_reservations_expiry
ON reservations(expires_at)
WHERE status = 'active';

-- Find reservations by screening
CREATE INDEX idx_reservations_screening
ON reservations(screening_id);

-- Retrieve booking history
CREATE INDEX idx_bookings_user
ON bookings(user_id, created_at DESC);

-- Find bookings for a screening
CREATE INDEX idx_bookings_screening
ON bookings(screening_id);

-- Find reservation seat references
CREATE INDEX idx_reservation_items_seat
ON reservation_items(screening_id, seat_id);

-- Find historical booking seat references
CREATE INDEX idx_booking_items_seat
ON booking_items(screening_id, seat_id);

-- Find screenings associated with physical seats
CREATE INDEX idx_screening_seats_seat
ON screening_seats(seat_id, auditorium_id);

-- Find payments associated with a booking
CREATE INDEX idx_payments_booking
ON payments(booking_id);

-- Find refunds associated with a payment
CREATE INDEX idx_refunds_payment
ON refunds(payment_id);

-- Payment reconciliation
CREATE INDEX idx_payments_reconciliation
ON payments(updated_at)
WHERE status IN ('pending', 'processing');

-- Refund reconciliation
CREATE INDEX idx_refunds_reconciliation
ON refunds(updated_at)
WHERE status IN ('pending', 'processing');