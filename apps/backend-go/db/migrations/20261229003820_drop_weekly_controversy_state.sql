-- +goose Up
DROP TABLE IF EXISTS weekly_controversy_state;
DROP SEQUENCE IF EXISTS weekly_controversy_state_id_seq;

COMMENT ON TABLE public.personal_digest_delivery_state IS 'Idempotent personal digest sends (month)';

-- +goose Down
CREATE TABLE public.weekly_controversy_state (
    id integer NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    user_id uuid NOT NULL,
    week_start date NOT NULL,
    anchor_film_id integer,
    anchor_catalog_item_id integer,
    title character varying(255),
    spread double precision,
    rater_count integer,
    min_rating double precision,
    max_rating double precision,
    sent_at timestamp with time zone,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    link_card_id integer
);

CREATE SEQUENCE public.weekly_controversy_state_id_seq
    AS integer
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;

ALTER SEQUENCE public.weekly_controversy_state_id_seq OWNED BY public.weekly_controversy_state.id;

ALTER TABLE ONLY public.weekly_controversy_state ALTER COLUMN id SET DEFAULT nextval('public.weekly_controversy_state_id_seq'::regclass);

ALTER TABLE ONLY public.weekly_controversy_state
    ADD CONSTRAINT uq_weekly_controversy_state_user_week UNIQUE (user_id, week_start);

ALTER TABLE ONLY public.weekly_controversy_state
    ADD CONSTRAINT weekly_controversy_state_pkey PRIMARY KEY (id);

CREATE INDEX ix_weekly_controversy_state_user_id ON public.weekly_controversy_state USING btree (user_id);

CREATE INDEX ix_weekly_controversy_state_week_start ON public.weekly_controversy_state USING btree (week_start);

ALTER TABLE ONLY public.weekly_controversy_state
    ADD CONSTRAINT fk_weekly_controversy_state_link_card_id_user_card FOREIGN KEY (link_card_id) REFERENCES public.user_card(id) ON DELETE SET NULL;

ALTER TABLE ONLY public.weekly_controversy_state
    ADD CONSTRAINT weekly_controversy_state_anchor_catalog_item_id_fkey FOREIGN KEY (anchor_catalog_item_id) REFERENCES public.catalog_item(id) ON DELETE SET NULL;

ALTER TABLE ONLY public.weekly_controversy_state
    ADD CONSTRAINT weekly_controversy_state_anchor_film_id_fkey FOREIGN KEY (anchor_film_id) REFERENCES public.film(id) ON DELETE SET NULL;

ALTER TABLE ONLY public.weekly_controversy_state
    ADD CONSTRAINT weekly_controversy_state_user_id_fkey FOREIGN KEY (user_id) REFERENCES public."user"(id) ON DELETE CASCADE;

COMMENT ON TABLE public.personal_digest_delivery_state IS 'Idempotent personal digest sends (week|month)';
