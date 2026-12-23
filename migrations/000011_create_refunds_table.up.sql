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

-- Reserve refund capacity as soon as a request is queued.
-- An actual parent write serializes requests even at stronger isolation levels.
CREATE FUNCTION cinema_check_refund() RETURNS trigger
LANGUAGE plpgsql SET search_path = pg_catalog, public AS $$
DECLARE
    paid bigint;
    allocated numeric;
BEGIN
    IF TG_OP = 'DELETE' THEN
        RAISE EXCEPTION 'Refund history cannot be deleted' USING ERRCODE = '23514';
    END IF;
    IF TG_OP = 'UPDATE' THEN
        IF NEW.payment_id <> OLD.payment_id OR NEW.amount <> OLD.amount
           OR (OLD.status = 'succeeded' AND NEW.status <> OLD.status) THEN
            RAISE EXCEPTION 'Immutable refund data changed' USING ERRCODE = '23514';
        END IF;
    END IF;
    IF NEW.status = 'failed' THEN
        RETURN NEW;
    END IF;

    UPDATE public.payments SET updated_at = clock_timestamp()
    WHERE id = NEW.payment_id AND status = 'succeeded'
    RETURNING amount INTO paid;
    IF NOT FOUND THEN
        RAISE EXCEPTION 'Refund requires a successful payment' USING ERRCODE = '23514';
    END IF;

    SELECT sum(amount) INTO allocated FROM public.refunds
    WHERE payment_id = NEW.payment_id AND status <> 'failed';
    IF allocated > paid THEN
        RAISE EXCEPTION 'Refunds exceed payment amount' USING ERRCODE = '23514';
    END IF;
    RETURN NEW;
END;
$$;

CREATE TRIGGER check_refund AFTER INSERT OR UPDATE OR DELETE ON refunds
FOR EACH ROW EXECUTE FUNCTION cinema_check_refund();

CREATE FUNCTION cinema_keep_successful_payment() RETURNS trigger
LANGUAGE plpgsql AS $$
BEGIN
    IF OLD.status = 'succeeded' AND
       (NEW.status, NEW.amount, NEW.currency, NEW.booking_id)
       IS DISTINCT FROM (OLD.status, OLD.amount, OLD.currency, OLD.booking_id) THEN
        RAISE EXCEPTION 'Successful payment cannot be reassigned or reversed'
            USING ERRCODE = '23514';
    END IF;
    RETURN NEW;
END;
$$;

CREATE TRIGGER keep_successful_payment BEFORE UPDATE ON payments
FOR EACH ROW EXECUTE FUNCTION cinema_keep_successful_payment();

CREATE TRIGGER touch_updated_at BEFORE UPDATE ON refunds
FOR EACH ROW EXECUTE FUNCTION cinema_touch_updated_at();
