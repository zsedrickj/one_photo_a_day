-- Users Table
CREATE TABLE IF NOT EXISTS users (
    id           SERIAL PRIMARY KEY,
    username     VARCHAR(50)  UNIQUE NOT NULL,
    email        VARCHAR(250) UNIQUE NOT NULL,
    password_hash TEXT         NOT NULL,
    avatar_url   TEXT         NOT NULL DEFAULT '',
    timezone     TEXT         NOT NULL DEFAULT 'Asia/Manila',
    created_at   TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at   TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

-- Posts Table
CREATE TABLE IF NOT EXISTS posts (
    id             SERIAL PRIMARY KEY,
    user_id        INT  REFERENCES users(id) ON DELETE CASCADE,
    image_url      TEXT NOT NULL,
    title          VARCHAR(280) NOT NULL DEFAULT '',
    is_public      BOOLEAN NOT NULL DEFAULT TRUE,
    likes_count    INT DEFAULT 0,
    dislikes_count INT DEFAULT 0,
    created_at     TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at     TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

-- Follows Table
CREATE TABLE IF NOT EXISTS follows (
    follower_id  INT REFERENCES users(id) ON DELETE CASCADE,
    following_id INT REFERENCES users(id) ON DELETE CASCADE,
    PRIMARY KEY (follower_id, following_id),
    created_at   TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at   TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

-- Reactions Table
CREATE TABLE IF NOT EXISTS reactions (
    id      SERIAL PRIMARY KEY,
    user_id INT  REFERENCES users(id) ON DELETE CASCADE,
    post_id INT  REFERENCES posts(id) ON DELETE CASCADE,
    is_like BOOLEAN NOT NULL,
    UNIQUE(user_id, post_id),
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

-- Index for daily post check
CREATE INDEX IF NOT EXISTS idx_posts_user_created ON posts(user_id, created_at);
-- Index for reactions auto-follow lookup
CREATE INDEX IF NOT EXISTS idx_reactions_user_post ON reactions(user_id, post_id);
-- Index for followers count
CREATE INDEX IF NOT EXISTS idx_follows_following ON follows(following_id);
