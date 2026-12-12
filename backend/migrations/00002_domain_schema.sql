-- +goose Up

CREATE TABLE users (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    first_name TEXT NOT NULL,
    last_name TEXT NOT NULL,
    email CITEXT NOT NULL UNIQUE,
    username CITEXT UNIQUE,
    is_new_user BOOLEAN NOT NULL DEFAULT TRUE,
    password_hash TEXT NOT NULL,
    role TEXT NOT NULL DEFAULT 'USER' CHECK (role IN ('USER', 'ADMIN')),
    bio TEXT NOT NULL DEFAULT '',
    avatar_url TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT users_onboarding_username_chk CHECK (is_new_user = TRUE OR username IS NOT NULL)
);

CREATE TABLE artists (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name TEXT NOT NULL,
    slug CITEXT NOT NULL UNIQUE,
    style TEXT NOT NULL DEFAULT '',
    biography TEXT NOT NULL DEFAULT '',
    artistic_decisions TEXT NOT NULL DEFAULT '',
    image_url TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE works (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    type TEXT NOT NULL CHECK (type IN ('ALBUM', 'SONG')),
    title TEXT NOT NULL,
    slug CITEXT NOT NULL UNIQUE,
    release_date DATE,
    cover_url TEXT,
    producers TEXT[] NOT NULL DEFAULT '{}',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_works_type_release_date ON works (type, release_date DESC);

CREATE TABLE work_artists (
    work_id UUID NOT NULL REFERENCES works(id) ON DELETE CASCADE,
    artist_id UUID NOT NULL REFERENCES artists(id) ON DELETE CASCADE,
    role TEXT NOT NULL DEFAULT 'PRIMARY',
    PRIMARY KEY (work_id, artist_id)
);

CREATE INDEX idx_work_artists_artist_id ON work_artists (artist_id);

CREATE TABLE albums (
    work_id UUID PRIMARY KEY REFERENCES works(id) ON DELETE CASCADE,
    release_type TEXT NOT NULL DEFAULT 'LP' CHECK (release_type IN ('LP', 'EP', 'LIVE', 'COMPILATION'))
);

CREATE TABLE songs (
    work_id UUID PRIMARY KEY REFERENCES works(id) ON DELETE CASCADE,
    album_work_id UUID REFERENCES albums(work_id) ON DELETE SET NULL,
    track_number INTEGER CHECK (track_number IS NULL OR track_number > 0),
    duration_seconds INTEGER CHECK (duration_seconds IS NULL OR duration_seconds > 0),
    lyrics_explanation TEXT NOT NULL DEFAULT ''
);

CREATE INDEX idx_songs_album_work_id ON songs (album_work_id);

CREATE TABLE historical_contexts (
    work_id UUID PRIMARY KEY REFERENCES works(id) ON DELETE CASCADE,
    summary TEXT NOT NULL,
    sociocultural_notes TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE creative_contexts (
    work_id UUID PRIMARY KEY REFERENCES works(id) ON DELETE CASCADE,
    artist_experience TEXT NOT NULL DEFAULT '',
    production_notes TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE fun_facts (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    work_id UUID REFERENCES works(id) ON DELETE CASCADE,
    artist_id UUID REFERENCES artists(id) ON DELETE CASCADE,
    content TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT fun_facts_target_chk CHECK (
        (work_id IS NOT NULL AND artist_id IS NULL)
        OR (work_id IS NULL AND artist_id IS NOT NULL)
    )
);

CREATE INDEX idx_fun_facts_work_id ON fun_facts (work_id) WHERE work_id IS NOT NULL;
CREATE INDEX idx_fun_facts_artist_id ON fun_facts (artist_id) WHERE artist_id IS NOT NULL;

CREATE TABLE reviews (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    work_id UUID NOT NULL REFERENCES works(id) ON DELETE CASCADE,
    rating NUMERIC(2,1) NOT NULL CHECK (
        rating >= 0.5 AND rating <= 5.0 AND (rating * 2) = FLOOR(rating * 2)
    ),
    review_text TEXT NOT NULL DEFAULT '',
    listened_at DATE NOT NULL DEFAULT CURRENT_DATE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (user_id, work_id)
);

CREATE INDEX idx_reviews_user_listened_at ON reviews (user_id, listened_at DESC);
CREATE INDEX idx_reviews_work_id ON reviews (work_id);

CREATE TABLE comments (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    work_id UUID REFERENCES works(id) ON DELETE CASCADE,
    artist_id UUID REFERENCES artists(id) ON DELETE CASCADE,
    body TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT comments_target_chk CHECK (
        (work_id IS NOT NULL AND artist_id IS NULL)
        OR (work_id IS NULL AND artist_id IS NOT NULL)
    )
);

CREATE INDEX idx_comments_work_created_at ON comments (work_id, created_at DESC) WHERE work_id IS NOT NULL;
CREATE INDEX idx_comments_artist_created_at ON comments (artist_id, created_at DESC) WHERE artist_id IS NOT NULL;

-- +goose Down

DROP TABLE IF EXISTS comments;
DROP TABLE IF EXISTS reviews;
DROP TABLE IF EXISTS fun_facts;
DROP TABLE IF EXISTS creative_contexts;
DROP TABLE IF EXISTS historical_contexts;
DROP TABLE IF EXISTS songs;
DROP TABLE IF EXISTS albums;
DROP TABLE IF EXISTS work_artists;
DROP TABLE IF EXISTS works;
DROP TABLE IF EXISTS artists;
DROP TABLE IF EXISTS users;
