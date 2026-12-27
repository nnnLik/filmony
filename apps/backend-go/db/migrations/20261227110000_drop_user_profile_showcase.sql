-- +goose Up
DROP TABLE IF EXISTS user_profile_showcase;

-- +goose Down
CREATE TABLE IF NOT EXISTS user_profile_showcase (
    user_id uuid NOT NULL,
    film_id integer NOT NULL,
    sort_order integer NOT NULL,
    CONSTRAINT user_profile_showcase_pkey PRIMARY KEY (user_id, sort_order),
    CONSTRAINT user_profile_showcase_user_id_film_id_key UNIQUE (user_id, film_id),
    CONSTRAINT user_profile_showcase_user_id_fkey FOREIGN KEY (user_id) REFERENCES public."user"(id) ON DELETE CASCADE,
    CONSTRAINT user_profile_showcase_film_id_fkey FOREIGN KEY (film_id) REFERENCES public.film(id) ON DELETE CASCADE
);
