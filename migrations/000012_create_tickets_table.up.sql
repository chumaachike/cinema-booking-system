CREATE TABLE tickets (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),

    booking_item_id UUID NOT NULL UNIQUE
        REFERENCES booking_items(id)
        ON DELETE RESTRICT,

    ticket_code VARCHAR(100) NOT NULL UNIQUE,

    status VARCHAR(20) NOT NULL DEFAULT 'issued'
        CHECK (status IN (
            'issued',
            'used',
            'cancelled'
        )),

    issued_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    used_at TIMESTAMPTZ,

    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    CHECK (
        status <> 'used'
        OR used_at IS NOT NULL
    )
);

CREATE TRIGGER touch_updated_at BEFORE UPDATE ON tickets
FOR EACH ROW EXECUTE FUNCTION cinema_touch_updated_at();
