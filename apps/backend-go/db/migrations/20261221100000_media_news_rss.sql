-- +goose Up
-- Media RSS news: sources, items, clusters, cluster members.

CREATE SEQUENCE IF NOT EXISTS media_rss_source_id_seq;

CREATE TABLE IF NOT EXISTS media_rss_source (
    id integer NOT NULL DEFAULT nextval('media_rss_source_id_seq'::regclass),
    slug character varying(32) NOT NULL,
    feed_url character varying(2048) NOT NULL,
    enabled boolean NOT NULL DEFAULT true,
    etag text,
    last_modified text,
    last_polled_at timestamp with time zone,
    last_success_at timestamp with time zone,
    last_error text,
    backoff_until timestamp with time zone,
    CONSTRAINT media_rss_source_pkey PRIMARY KEY (id),
    CONSTRAINT media_rss_source_slug_key UNIQUE (slug)
);

ALTER SEQUENCE media_rss_source_id_seq OWNED BY media_rss_source.id;

CREATE SEQUENCE IF NOT EXISTS media_news_item_id_seq;

CREATE TABLE IF NOT EXISTS media_news_item (
    id integer NOT NULL DEFAULT nextval('media_news_item_id_seq'::regclass),
    source_id integer NOT NULL,
    guid character varying(2048) NOT NULL,
    title text NOT NULL,
    summary text NOT NULL DEFAULT '',
    link character varying(2048) NOT NULL,
    image_url character varying(2048),
    published_at timestamp with time zone NOT NULL,
    fetched_at timestamp with time zone NOT NULL DEFAULT now(),
    CONSTRAINT media_news_item_pkey PRIMARY KEY (id),
    CONSTRAINT media_news_item_source_id_guid_key UNIQUE (source_id, guid),
    CONSTRAINT media_news_item_source_id_fkey FOREIGN KEY (source_id) REFERENCES media_rss_source(id) ON DELETE CASCADE
);

ALTER SEQUENCE media_news_item_id_seq OWNED BY media_news_item.id;

CREATE SEQUENCE IF NOT EXISTS media_news_cluster_id_seq;

CREATE TABLE IF NOT EXISTS media_news_cluster (
    id integer NOT NULL DEFAULT nextval('media_news_cluster_id_seq'::regclass),
    sort_at timestamp with time zone NOT NULL,
    canonical_title text NOT NULL,
    canonical_link character varying(2048) NOT NULL,
    primary_image_url character varying(2048),
    primary_source_id integer NOT NULL,
    created_at timestamp with time zone NOT NULL DEFAULT now(),
    CONSTRAINT media_news_cluster_pkey PRIMARY KEY (id),
    CONSTRAINT media_news_cluster_primary_source_id_fkey FOREIGN KEY (primary_source_id) REFERENCES media_rss_source(id)
);

ALTER SEQUENCE media_news_cluster_id_seq OWNED BY media_news_cluster.id;

CREATE TABLE IF NOT EXISTS media_news_cluster_member (
    cluster_id integer NOT NULL,
    item_id integer NOT NULL,
    CONSTRAINT media_news_cluster_member_pkey PRIMARY KEY (cluster_id, item_id),
    CONSTRAINT media_news_cluster_member_item_id_key UNIQUE (item_id),
    CONSTRAINT media_news_cluster_member_cluster_id_fkey FOREIGN KEY (cluster_id) REFERENCES media_news_cluster(id) ON DELETE CASCADE,
    CONSTRAINT media_news_cluster_member_item_id_fkey FOREIGN KEY (item_id) REFERENCES media_news_item(id) ON DELETE CASCADE
);

CREATE INDEX IF NOT EXISTS ix_media_news_item_published_at ON media_news_item (published_at);
CREATE INDEX IF NOT EXISTS ix_media_news_cluster_sort_at_id ON media_news_cluster (sort_at DESC, id DESC);

INSERT INTO media_rss_source (slug, feed_url)
VALUES
    ('kinopoisk', 'https://www.kinopoisk.ru/news.rss'),
    ('film_ru', 'https://www.film.ru/rss.xml'),
    ('kg_portal', 'https://kg-portal.ru/rss/news_all.rss')
ON CONFLICT (slug) DO NOTHING;
