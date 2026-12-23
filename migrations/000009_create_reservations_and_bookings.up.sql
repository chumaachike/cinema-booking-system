CREATE TABLE reservations (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),

    user_id UUID NOT NULL REFERENCES users(id),
    screening_id UUID NOT NULL REFERENCES screenings(id),

    status VARCHAR(20) NOT NULL DEFAULT 'active'
        CHECK (
            status IN (
                'active',
                'expired',
                'released',
                'converted'
            )
        ),

    expires_at TIMESTAMPTZ NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    CHECK (expires_at > created_at),

    UNIQUE (id, screening_id),
    UNIQUE (id, user_id, screening_id)
);

ALTER TABLE screening_seats
ADD COLUMN reservation_id UUID;

ALTER TABLE screening_seats
ADD CONSTRAINT fk_screening_seat_reservation
FOREIGN KEY (reservation_id, screening_id)
REFERENCES reservations(id, screening_id);

ALTER TABLE screening_seats
ADD CONSTRAINT valid_hold_owner
CHECK (
    (status = 'held' AND reservation_id IS NOT NULL)
    OR
    (status <> 'held' AND reservation_id IS NULL)
);

CREATE TABLE reservation_items (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),

    reservation_id UUID NOT NULL,
    screening_id UUID NOT NULL,
    seat_id UUID NOT NULL,

    unit_price BIGINT NOT NULL
        CHECK (unit_price >= 0),

    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    FOREIGN KEY (reservation_id, screening_id)
        REFERENCES reservations(id, screening_id),

    FOREIGN KEY (screening_id, seat_id)
        REFERENCES screening_seats(screening_id, seat_id),

    UNIQUE (reservation_id, seat_id, unit_price),
    UNIQUE (reservation_id, seat_id)
);

CREATE TABLE bookings (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),

    reservation_id UUID NOT NULL UNIQUE,
    user_id UUID NOT NULL,
    screening_id UUID NOT NULL,

    booking_reference VARCHAR(32) NOT NULL UNIQUE,

    status VARCHAR(20) NOT NULL DEFAULT 'pending_payment'
        CHECK (
            status IN (
                'pending_payment',
                'confirmed',
                'cancelled',
                'failed'
            )
        ),

    total_amount BIGINT NOT NULL
        CHECK (total_amount >= 0),

    currency CHAR(3) NOT NULL DEFAULT 'GBP' CHECK (currency ~ '^[A-Z]{3}$'),

    confirmed_at TIMESTAMPTZ,
    cancelled_at TIMESTAMPTZ,

    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    FOREIGN KEY (reservation_id, user_id, screening_id)
        REFERENCES reservations(id, user_id, screening_id),

    UNIQUE (id, screening_id, reservation_id),
    UNIQUE (id, total_amount, currency),

    CHECK (
        status <> 'confirmed'
        OR confirmed_at IS NOT NULL
    ),

    CHECK (
        status <> 'cancelled'
        OR cancelled_at IS NOT NULL
    )
);

CREATE TABLE booking_items (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),

    booking_id UUID NOT NULL,
    reservation_id UUID NOT NULL,
    screening_id UUID NOT NULL,
    seat_id UUID NOT NULL,

    unit_price BIGINT NOT NULL
        CHECK (unit_price >= 0),

    released_at TIMESTAMPTZ,

    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    FOREIGN KEY (booking_id, screening_id, reservation_id)
        REFERENCES bookings(id, screening_id, reservation_id),

    FOREIGN KEY (reservation_id, seat_id, unit_price)
        REFERENCES reservation_items(reservation_id, seat_id, unit_price),

    FOREIGN KEY (screening_id, seat_id)
        REFERENCES screening_seats(screening_id, seat_id),

    UNIQUE (booking_id, seat_id)
);

CREATE UNIQUE INDEX uq_active_booking_seat
ON booking_items (screening_id, seat_id)
WHERE released_at IS NULL;

CREATE TRIGGER touch_updated_at BEFORE UPDATE ON reservations
FOR EACH ROW EXECUTE FUNCTION cinema_touch_updated_at();

CREATE TRIGGER touch_updated_at BEFORE UPDATE ON bookings
FOR EACH ROW EXECUTE FUNCTION cinema_touch_updated_at();
