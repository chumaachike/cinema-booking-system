CREATE TABLE screenings (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    movie_id UUID NOT NULL REFERENCES movies(id),
    auditorium_id UUID NOT NULL REFERENCES auditoriums(id),

    starts_at TIMESTAMPTZ NOT NULL,
    ends_at TIMESTAMPTZ NOT NULL,

    base_price BIGINT NOT NULL CHECK (base_price >= 0),
    currency CHAR(3) NOT NULL DEFAULT 'GBP' CHECK (currency ~ '^[A-Z]{3}$'),

    status VARCHAR(20) NOT NULL DEFAULT 'scheduled'
        CHECK (status IN (
            'scheduled',
            'cancelled',
            'completed'
        )),

    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    CHECK (ends_at > starts_at),
    UNIQUE (id, auditorium_id)
);

CREATE TRIGGER touch_updated_at BEFORE UPDATE ON screenings
FOR EACH ROW EXECUTE FUNCTION cinema_touch_updated_at();
