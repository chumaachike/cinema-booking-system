CREATE TABLE seats (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    auditorium_id UUID NOT NULL REFERENCES auditoriums(id)
        ON DELETE RESTRICT,
    row_label VARCHAR(10) NOT NULL,
    seat_number INTEGER NOT NULL CHECK (seat_number > 0),
    seat_type VARCHAR(20) NOT NULL DEFAULT 'standard',
    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    UNIQUE (auditorium_id, row_label, seat_number),

    CHECK (seat_type IN (
        'standard',
        'premium',
        'accessible'
    ))
);

CREATE TRIGGER touch_updated_at BEFORE UPDATE ON seats
FOR EACH ROW EXECUTE FUNCTION cinema_touch_updated_at();
