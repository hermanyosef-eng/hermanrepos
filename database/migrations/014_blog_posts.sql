BEGIN;

CREATE TABLE blog_posts (
    id           uuid        PRIMARY KEY DEFAULT gen_random_uuid(),
    title        text        NOT NULL,
    slug         text        NOT NULL UNIQUE,
    category     text        NOT NULL CHECK (category IN ('help', 'faq', 'privacy', 'pemberitahuan', 'artikel')),
    content      text        NOT NULL,
    cover_url    text        NOT NULL DEFAULT '',
    status       text        NOT NULL DEFAULT 'DRAFT' CHECK (status IN ('DRAFT', 'PUBLISHED')),
    author_id    uuid        NOT NULL REFERENCES users (id),
    wp_post_id   bigint,
    published_at timestamptz,
    created_at   timestamptz NOT NULL DEFAULT now(),
    updated_at   timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX blog_posts_published_idx ON blog_posts (published_at DESC) WHERE status = 'PUBLISHED';

CREATE TRIGGER blog_posts_set_updated_at BEFORE UPDATE ON blog_posts
    FOR EACH ROW EXECUTE FUNCTION set_updated_at();

COMMENT ON COLUMN blog_posts.content IS 'Markdown';
COMMENT ON COLUMN blog_posts.wp_post_id IS 'ID salinannya di WordPress, NULL jika belum pernah tersinkron';

COMMIT;
