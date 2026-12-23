CREATE TABLE movies (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    title VARCHAR(255) NOT NULL,
    description TEXT,
    duration_minutes INTEGER NOT NULL,
    release_date DATE,
    age_rating VARCHAR(10),
    language VARCHAR(50),
    director VARCHAR(255),
    poster_url TEXT,
    trailer_url TEXT,
    status VARCHAR(20) NOT NULL DEFAULT 'draft',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    CONSTRAINT valid_movie_duration
        CHECK (duration_minutes > 0),

    CONSTRAINT valid_movie_status
        CHECK (status IN ('draft', 'published', 'archived'))
);

CREATE TRIGGER touch_updated_at BEFORE UPDATE ON movies
FOR EACH ROW EXECUTE FUNCTION cinema_touch_updated_at();
