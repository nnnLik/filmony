-- +goose Up
-- Discovery UI refresh: feed prefs, dismissals, trailer reminders, profile showcase.

CREATE TABLE IF NOT EXISTS user_hidden_feed_source (
    user_id uuid NOT NULL,
    source_slug character varying NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT user_hidden_feed_source_pkey PRIMARY KEY (user_id, source_slug),
    CONSTRAINT user_hidden_feed_source_user_id_fkey FOREIGN KEY (user_id) REFERENCES public."user"(id) ON DELETE CASCADE
);

CREATE TABLE IF NOT EXISTS user_feed_dismissal (
    user_id uuid NOT NULL,
    target_type character varying NOT NULL,
    target_id integer NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT user_feed_dismissal_pkey PRIMARY KEY (user_id, target_type, target_id),
    CONSTRAINT user_feed_dismissal_target_type_check CHECK (target_type = 'media_news'),
    CONSTRAINT user_feed_dismissal_user_id_fkey FOREIGN KEY (user_id) REFERENCES public."user"(id) ON DELETE CASCADE
);

CREATE TABLE IF NOT EXISTS user_trailer_reminder (
    user_id uuid NOT NULL,
    film_id integer NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT user_trailer_reminder_pkey PRIMARY KEY (user_id, film_id),
    CONSTRAINT user_trailer_reminder_user_id_fkey FOREIGN KEY (user_id) REFERENCES public."user"(id) ON DELETE CASCADE,
    CONSTRAINT user_trailer_reminder_film_id_fkey FOREIGN KEY (film_id) REFERENCES public.film(id) ON DELETE CASCADE
);

CREATE TABLE IF NOT EXISTS user_profile_showcase (
    user_id uuid NOT NULL,
    film_id integer NOT NULL,
    sort_order integer NOT NULL,
    CONSTRAINT user_profile_showcase_pkey PRIMARY KEY (user_id, sort_order),
    CONSTRAINT user_profile_showcase_user_id_film_id_key UNIQUE (user_id, film_id),
    CONSTRAINT user_profile_showcase_user_id_fkey FOREIGN KEY (user_id) REFERENCES public."user"(id) ON DELETE CASCADE,
    CONSTRAINT user_profile_showcase_film_id_fkey FOREIGN KEY (film_id) REFERENCES public.film(id) ON DELETE CASCADE
);

CREATE INDEX IF NOT EXISTS ix_user_feed_dismissal_user_target ON user_feed_dismissal (user_id, target_type, target_id);
CREATE INDEX IF NOT EXISTS ix_user_trailer_reminder_user_id ON user_trailer_reminder (user_id);

-- +goose Down
DROP TABLE IF EXISTS user_profile_showcase;
DROP TABLE IF EXISTS user_trailer_reminder;
DROP TABLE IF EXISTS user_feed_dismissal;
DROP TABLE IF EXISTS user_hidden_feed_source;
