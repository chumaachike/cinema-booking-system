CREATE TABLE refunds (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),

    payment_id UUID NOT NULL
        REFERENCES payments(id) ON DELETE RESTRICT,

    provider_refund_id VARCHAR(255) UNIQUE,

    idempotency_key VARCHAR(255) NOT NULL UNIQUE,

    amount BIGINT NOT NULL CHECK (amount > 0),

    status VARCHAR(20) NOT NULL DEFAULT 'pending'
        CHECK (status IN (
            'pending',
            'processing',
            'succeeded',
            'failed'
        )),

    reason TEXT,
    failure_reason TEXT,
    refunded_at TIMESTAMPTZ,

    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    CHECK (
        status <> 'succeeded'
        OR refunded_at IS NOT NULL
    )
);