-- =========================
-- USERS
-- =========================

CREATE TABLE users (
    id BIGSERIAL PRIMARY KEY,
    email TEXT NOT NULL UNIQUE,
    password TEXT NOT NULL,
    refresh_token TEXT DEFAULT NULL,
    created_at TIMESTAMP NOT NULL DEFAULT NOW()
);


-- =========================
-- USER FOLLOWS
-- =========================

CREATE TABLE user_follows (
    follower_id BIGINT NOT NULL
        REFERENCES users(id) ON DELETE CASCADE,

    following_id BIGINT NOT NULL
        REFERENCES users(id) ON DELETE CASCADE,

    created_at TIMESTAMP NOT NULL DEFAULT NOW(),

    -- prevents duplicate follows
    PRIMARY KEY (follower_id, following_id)
);

-- fast lookup: who I follow
CREATE INDEX idx_user_follows_follower_id
ON user_follows(follower_id);

-- fast lookup: who follows me
CREATE INDEX idx_user_follows_following_id
ON user_follows(following_id);


-- =========================
-- POSTS
-- =========================

CREATE TABLE posts (
    id BIGSERIAL PRIMARY KEY,
    user_id BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    content TEXT NOT NULL,
    is_public BOOLEAN NOT NULL DEFAULT FALSE,
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP NOT NULL DEFAULT NOW()
);
-- Index for user profile posts
CREATE INDEX idx_posts_user_id ON posts(user_id);
-- Index for feed ordering
CREATE INDEX idx_posts_created_at ON posts(created_at DESC);

-- =========================
-- POST IMAGES
-- =========================

CREATE TABLE post_images (
    id BIGSERIAL PRIMARY KEY,
    post_id BIGINT NOT NULL REFERENCES posts(id) ON DELETE CASCADE,
    image_url TEXT NOT NULL,
    is_featured BOOLEAN NOT NULL DEFAULT FALSE,
    position SMALLINT NOT NULL DEFAULT 0
);
-- fast lookup
CREATE INDEX idx_post_images_post_id ON post_images(post_id);
-- IMPORTANT: ensure only one featured image per post
CREATE UNIQUE INDEX idx_post_images_featured_unique ON post_images(post_id) WHERE is_featured = TRUE;