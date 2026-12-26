-- +goose Up
DROP TABLE IF EXISTS taste_quiz_session_card;
DROP TABLE IF EXISTS taste_quiz_session;
DROP TABLE IF EXISTS taste_quiz_invite;
DROP TABLE IF EXISTS taste_quiz_pair_progress;

-- +goose Down
CREATE TABLE public.taste_quiz_invite (
    id uuid NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    owner_user_id uuid NOT NULL,
    token character varying(64) NOT NULL,
    expires_at timestamp with time zone NOT NULL
);

CREATE TABLE public.taste_quiz_pair_progress (
    id uuid NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    guesser_user_id uuid NOT NULL,
    owner_user_id uuid NOT NULL,
    points_sum double precision DEFAULT '0'::double precision NOT NULL,
    attempts integer DEFAULT 0 NOT NULL,
    played_card_ids json DEFAULT '[]'::json NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT ck_taste_quiz_attempts_nonneg CHECK ((attempts >= 0)),
    CONSTRAINT ck_taste_quiz_no_self_pair CHECK ((guesser_user_id <> owner_user_id)),
    CONSTRAINT ck_taste_quiz_points_nonneg CHECK ((points_sum >= (0)::double precision))
);

CREATE TABLE public.taste_quiz_session (
    id uuid NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    guesser_user_id uuid NOT NULL,
    owner_user_id uuid NOT NULL,
    status character varying(16) DEFAULT 'active'::character varying NOT NULL,
    round_points double precision DEFAULT '0'::double precision NOT NULL,
    started_at timestamp with time zone DEFAULT now() NOT NULL,
    finished_at timestamp with time zone
);

CREATE TABLE public.taste_quiz_session_card (
    id uuid NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    session_id uuid NOT NULL,
    card_id integer NOT NULL,
    order_index integer NOT NULL,
    snapshot_title character varying(255) NOT NULL,
    snapshot_poster_url character varying(2048),
    snapshot_company character varying(32) NOT NULL,
    snapshot_mood_before character varying(32) NOT NULL,
    snapshot_owner_rating double precision NOT NULL,
    snapshot_mood_after character varying(32) NOT NULL,
    snapshot_watch_note text DEFAULT ''::text NOT NULL,
    guess_rating double precision,
    points double precision,
    verdict_key character varying(16),
    answered_at timestamp with time zone
);

ALTER TABLE ONLY public.taste_quiz_invite
    ADD CONSTRAINT taste_quiz_invite_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.taste_quiz_invite
    ADD CONSTRAINT taste_quiz_invite_token_key UNIQUE (token);

ALTER TABLE ONLY public.taste_quiz_pair_progress
    ADD CONSTRAINT taste_quiz_pair_progress_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.taste_quiz_session_card
    ADD CONSTRAINT taste_quiz_session_card_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.taste_quiz_session
    ADD CONSTRAINT taste_quiz_session_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.taste_quiz_pair_progress
    ADD CONSTRAINT uq_taste_quiz_pair_progress UNIQUE (guesser_user_id, owner_user_id);

CREATE INDEX ix_taste_quiz_invite_owner_user_id ON public.taste_quiz_invite USING btree (owner_user_id);

CREATE UNIQUE INDEX ix_taste_quiz_invite_token ON public.taste_quiz_invite USING btree (token);

CREATE INDEX ix_taste_quiz_pair_progress_guesser_user_id ON public.taste_quiz_pair_progress USING btree (guesser_user_id);

CREATE INDEX ix_taste_quiz_pair_progress_owner_user_id ON public.taste_quiz_pair_progress USING btree (owner_user_id);

CREATE INDEX ix_taste_quiz_session_active_pair ON public.taste_quiz_session USING btree (guesser_user_id, owner_user_id, status);

CREATE INDEX ix_taste_quiz_session_card_card_id ON public.taste_quiz_session_card USING btree (card_id);

CREATE INDEX ix_taste_quiz_session_card_session_id ON public.taste_quiz_session_card USING btree (session_id);

CREATE INDEX ix_taste_quiz_session_guesser_user_id ON public.taste_quiz_session USING btree (guesser_user_id);

CREATE INDEX ix_taste_quiz_session_owner_user_id ON public.taste_quiz_session USING btree (owner_user_id);

CREATE INDEX ix_taste_quiz_session_status ON public.taste_quiz_session USING btree (status);

ALTER TABLE ONLY public.taste_quiz_invite
    ADD CONSTRAINT taste_quiz_invite_owner_user_id_fkey FOREIGN KEY (owner_user_id) REFERENCES public."user"(id) ON DELETE CASCADE;

ALTER TABLE ONLY public.taste_quiz_pair_progress
    ADD CONSTRAINT taste_quiz_pair_progress_guesser_user_id_fkey FOREIGN KEY (guesser_user_id) REFERENCES public."user"(id) ON DELETE CASCADE;

ALTER TABLE ONLY public.taste_quiz_pair_progress
    ADD CONSTRAINT taste_quiz_pair_progress_owner_user_id_fkey FOREIGN KEY (owner_user_id) REFERENCES public."user"(id) ON DELETE CASCADE;

ALTER TABLE ONLY public.taste_quiz_session_card
    ADD CONSTRAINT taste_quiz_session_card_card_id_fkey FOREIGN KEY (card_id) REFERENCES public.user_card(id) ON DELETE CASCADE;

ALTER TABLE ONLY public.taste_quiz_session_card
    ADD CONSTRAINT taste_quiz_session_card_session_id_fkey FOREIGN KEY (session_id) REFERENCES public.taste_quiz_session(id) ON DELETE CASCADE;

ALTER TABLE ONLY public.taste_quiz_session
    ADD CONSTRAINT taste_quiz_session_guesser_user_id_fkey FOREIGN KEY (guesser_user_id) REFERENCES public."user"(id) ON DELETE CASCADE;

ALTER TABLE ONLY public.taste_quiz_session
    ADD CONSTRAINT taste_quiz_session_owner_user_id_fkey FOREIGN KEY (owner_user_id) REFERENCES public."user"(id) ON DELETE CASCADE;
