-- +goose Up
DROP TABLE IF EXISTS user_collection_pin;
DROP SEQUENCE IF EXISTS user_collection_pin_id_seq;

-- +goose Down
CREATE TABLE public.user_collection_pin (
    user_id uuid NOT NULL,
    collection_id integer NOT NULL,
    sort_order integer DEFAULT 0 NOT NULL,
    pinned_at timestamp with time zone DEFAULT now() NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    id integer NOT NULL
);

CREATE SEQUENCE public.user_collection_pin_id_seq
    AS integer
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;

ALTER SEQUENCE public.user_collection_pin_id_seq OWNED BY public.user_collection_pin.id;

ALTER TABLE ONLY public.user_collection_pin ALTER COLUMN id SET DEFAULT nextval('public.user_collection_pin_id_seq'::regclass);

ALTER TABLE ONLY public.user_collection_pin
    ADD CONSTRAINT uq_user_collection_pin_user_collection UNIQUE (user_id, collection_id);

ALTER TABLE ONLY public.user_collection_pin
    ADD CONSTRAINT user_collection_pin_pkey PRIMARY KEY (id);

CREATE INDEX ix_user_collection_pin_user_id ON public.user_collection_pin USING btree (user_id);

CREATE INDEX ix_user_collection_pin_user_id_sort_order ON public.user_collection_pin USING btree (user_id, sort_order);

ALTER TABLE ONLY public.user_collection_pin
    ADD CONSTRAINT fk_user_collection_pin_collection_id_collection FOREIGN KEY (collection_id) REFERENCES public.collection(id) ON DELETE CASCADE;

ALTER TABLE ONLY public.user_collection_pin
    ADD CONSTRAINT fk_user_collection_pin_user_id_user FOREIGN KEY (user_id) REFERENCES public."user"(id) ON DELETE CASCADE;
