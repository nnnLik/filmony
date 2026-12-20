-- +goose Up
-- Comments on media news clusters (in-app discussion; article link stays external).

CREATE SEQUENCE IF NOT EXISTS media_news_comment_id_seq;

CREATE TABLE IF NOT EXISTS media_news_comment (
    id integer NOT NULL DEFAULT nextval('media_news_comment_id_seq'::regclass),
    created_at timestamp without time zone DEFAULT now() NOT NULL,
    media_news_id integer NOT NULL,
    user_id uuid NOT NULL,
    parent_comment_id integer,
    text character varying(250) NOT NULL,
    CONSTRAINT media_news_comment_pkey PRIMARY KEY (id),
    CONSTRAINT media_news_comment_media_news_id_fkey FOREIGN KEY (media_news_id) REFERENCES media_news_cluster(id) ON DELETE CASCADE,
    CONSTRAINT media_news_comment_parent_comment_id_fkey FOREIGN KEY (parent_comment_id) REFERENCES media_news_comment(id) ON DELETE CASCADE,
    CONSTRAINT media_news_comment_user_id_fkey FOREIGN KEY (user_id) REFERENCES public."user"(id) ON DELETE CASCADE
);

ALTER SEQUENCE media_news_comment_id_seq OWNED BY media_news_comment.id;

CREATE INDEX IF NOT EXISTS ix_media_news_comment_media_news_id ON media_news_comment (media_news_id);
CREATE INDEX IF NOT EXISTS ix_media_news_comment_parent_comment_id ON media_news_comment (parent_comment_id);
CREATE INDEX IF NOT EXISTS ix_media_news_comment_user_id ON media_news_comment (user_id);
CREATE INDEX IF NOT EXISTS ix_media_news_comment_post_parent_id ON media_news_comment (media_news_id, parent_comment_id, id);

-- +goose Down
DROP TABLE IF EXISTS media_news_comment;
DROP SEQUENCE IF EXISTS media_news_comment_id_seq;
