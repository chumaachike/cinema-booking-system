CREATE TABLE payments (
    id BIGSERIAL PRIMARY KEY,

    booking_id UUID NOT NULL
        REFERENCES bookings(id) ON DELETE RESTRICT

    provider VARCHAR(50) NOT NULL,
    provider_payment_id VARCHAR(255),

    idempotency_key VARCHAR(255) NOT NULL UNIQUE,

    amount BIGINT NOT NULL CHECK (amount > 0),
    currency CHAR(3) NOT NULL DEFAULT 'GBP',

    status VARCHAR(20) NOT NULL DEFAULT 'pending'
        CHECK (status IN (
            'pending',
            'processing',
            'succeeded',
            'failed',
            'cancelled'
        )),

    failure_reason TEXT,
    paid_at TIMESTAMPTZ,

    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    UNIQUE (provider, provider_payment_id),

    CHECK (
        status <> 'succeeded' OR paid_at IS NOT NULL
    )
);

CREATE UNIQUE INDEX uq_successful_payment_per_booking
ON payments (booking_id)
WHERE status = 'succeeded';