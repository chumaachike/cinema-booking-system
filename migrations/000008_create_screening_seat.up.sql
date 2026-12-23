ALTER TABLE seats
ADD CONSTRAINT seats_id_auditorium_unique
UNIQUE (id, auditorium_id);

CREATE TABLE screening_seats (
    screening_id UUID NOT NULL,
    seat_id UUID NOT NULL,
    auditorium_id UUID NOT NULL,

    status VARCHAR(20) NOT NULL DEFAULT 'available'
        CHECK (status IN (
            'available',
            'held',
            'booked'
        )),

    price BIGINT NOT NULL CHECK (price >= 0),
    held_until TIMESTAMPTZ,

    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    PRIMARY KEY (screening_id, seat_id),

    FOREIGN KEY (screening_id, auditorium_id)
        REFERENCES screenings(id, auditorium_id),

    FOREIGN KEY (seat_id, auditorium_id)
        REFERENCES seats(id, auditorium_id),

    CHECK (
        (status = 'held' AND held_until IS NOT NULL)
        OR
        (status <> 'held' AND held_until IS NULL)
    )
);

CREATE INDEX idx_screenings_movie_starts_at
ON screenings (movie_id, starts_at);

CREATE INDEX idx_screenings_auditorium_starts_at
ON screenings (auditorium_id, starts_at);

CREATE INDEX idx_screening_seats_status
ON screening_seats (screening_id, status);

CREATE INDEX idx_screening_seats_expiry
ON screening_seats (held_until)
WHERE status = 'held';

CREATE TRIGGER touch_updated_at BEFORE UPDATE ON screening_seats
FOR EACH ROW EXECUTE FUNCTION cinema_touch_updated_at();
