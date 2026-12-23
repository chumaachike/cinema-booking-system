CREATE TABLE auditoriums (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    cinema_id UUID NOT NULL REFERENCES cinemas(id)
        ON DELETE RESTRICT,
    name VARCHAR(100) NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    UNIQUE (cinema_id, name)
);

CREATE TRIGGER touch_updated_at BEFORE UPDATE ON auditoriums
FOR EACH ROW EXECUTE FUNCTION cinema_touch_updated_at();
