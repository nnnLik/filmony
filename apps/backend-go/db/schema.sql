--
-- PostgreSQL database dump
--

\restrict Gyr2PS2syTBttNfqHYhITIbz0bfzQwvt78AOW7AjqrBOnabCtnEfhiKs6XWbdeq

-- Dumped from database version 18.1
-- Dumped by pg_dump version 18.1

SET statement_timeout = 0;
SET lock_timeout = 0;
SET idle_in_transaction_session_timeout = 0;
SET transaction_timeout = 0;
SET client_encoding = 'UTF8';
SET standard_conforming_strings = on;
SELECT pg_catalog.set_config('search_path', '', false);
SET check_function_bodies = false;
SET xmloption = content;
SET client_min_messages = warning;
SET row_security = off;

SET default_tablespace = '';

SET default_table_access_method = heap;

--
-- Name: achievement; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.achievement (
    slug character varying(64) NOT NULL,
    collection_slug character varying(64),
    kind character varying(16) DEFAULT 'collection'::character varying NOT NULL,
    family_slug character varying(64),
    tier smallint,
    target_value integer,
    progress_metric character varying(64),
    sort_order integer DEFAULT 0 NOT NULL,
    title character varying(255) NOT NULL,
    description text,
    icon_key character varying(64),
    holders_count integer DEFAULT 0 NOT NULL,
    eligible_users_count integer DEFAULT 0 NOT NULL,
    rarity_percent numeric(8,4),
    rarity_calculated_at timestamp with time zone,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    id integer NOT NULL
);


--
-- Name: achievement_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

CREATE SEQUENCE public.achievement_id_seq
    AS integer
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: achievement_id_seq; Type: SEQUENCE OWNED BY; Schema: public; Owner: -
--

ALTER SEQUENCE public.achievement_id_seq OWNED BY public.achievement.id;


--
-- Name: alembic_version; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.alembic_version (
    version_num character varying(32) NOT NULL
);


--
-- Name: card_comment; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.card_comment (
    card_id integer CONSTRAINT movie_card_comment_movie_card_id_not_null NOT NULL,
    user_id uuid CONSTRAINT movie_card_comment_user_id_not_null NOT NULL,
    parent_comment_id integer,
    text character varying(250) CONSTRAINT movie_card_comment_text_not_null NOT NULL,
    created_at timestamp without time zone DEFAULT now() CONSTRAINT movie_card_comment_created_at_not_null NOT NULL,
    id integer CONSTRAINT movie_card_comment_id_not_null NOT NULL,
    image_url character varying(2048)
);


--
-- Name: card_tag; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.card_tag (
    card_id integer CONSTRAINT movie_card_tag_movie_card_id_not_null NOT NULL,
    tag character varying(40) CONSTRAINT movie_card_tag_tag_not_null NOT NULL,
    created_at timestamp without time zone DEFAULT now() CONSTRAINT movie_card_tag_created_at_not_null NOT NULL,
    id integer CONSTRAINT movie_card_tag_id_not_null NOT NULL
);


--
-- Name: catalog_item; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.catalog_item (
    id integer NOT NULL,
    provider character varying(64) NOT NULL,
    external_id character varying(255) NOT NULL,
    film_id integer,
    game_id integer,
    created_at timestamp without time zone DEFAULT now() NOT NULL
);


--
-- Name: catalog_item_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

CREATE SEQUENCE public.catalog_item_id_seq
    AS integer
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: catalog_item_id_seq; Type: SEQUENCE OWNED BY; Schema: public; Owner: -
--

ALTER SEQUENCE public.catalog_item_id_seq OWNED BY public.catalog_item.id;


--
-- Name: collection; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.collection (
    slug character varying(64) NOT NULL,
    kind character varying(16) NOT NULL,
    title character varying(255) NOT NULL,
    description text,
    season_year integer,
    is_active boolean DEFAULT true NOT NULL,
    film_count integer DEFAULT 0 NOT NULL,
    content_updated_at timestamp with time zone DEFAULT now() NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    cover_url character varying(2048),
    director_kinopoisk_id integer,
    id integer NOT NULL
);


--
-- Name: collection_film; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.collection_film (
    collection_id integer NOT NULL,
    film_id integer NOT NULL,
    sort_order integer DEFAULT 0 NOT NULL,
    seed_imdb_id character varying(16),
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    id integer NOT NULL
);


--
-- Name: collection_film_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

CREATE SEQUENCE public.collection_film_id_seq
    AS integer
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: collection_film_id_seq; Type: SEQUENCE OWNED BY; Schema: public; Owner: -
--

ALTER SEQUENCE public.collection_film_id_seq OWNED BY public.collection_film.id;


--
-- Name: collection_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

CREATE SEQUENCE public.collection_id_seq
    AS integer
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: collection_id_seq; Type: SEQUENCE OWNED BY; Schema: public; Owner: -
--

ALTER SEQUENCE public.collection_id_seq OWNED BY public.collection.id;


--
-- Name: feed_post; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.feed_post (
    id integer NOT NULL,
    created_at timestamp without time zone DEFAULT now() NOT NULL,
    user_id uuid NOT NULL,
    body text NOT NULL,
    image_url character varying(2048),
    referenced_card_id integer,
    source_comment_id integer,
    watch_session_id uuid,
    achievement_id integer
);


--
-- Name: feed_post_comment; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.feed_post_comment (
    id integer NOT NULL,
    created_at timestamp without time zone DEFAULT now() NOT NULL,
    feed_post_id integer NOT NULL,
    user_id uuid NOT NULL,
    parent_comment_id integer,
    text character varying(250) NOT NULL
);


--
-- Name: feed_post_comment_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

CREATE SEQUENCE public.feed_post_comment_id_seq
    AS integer
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: feed_post_comment_id_seq; Type: SEQUENCE OWNED BY; Schema: public; Owner: -
--

ALTER SEQUENCE public.feed_post_comment_id_seq OWNED BY public.feed_post_comment.id;


--
-- Name: media_news_comment; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.media_news_comment (
    id integer NOT NULL,
    created_at timestamp without time zone DEFAULT now() NOT NULL,
    media_news_id integer NOT NULL,
    user_id uuid NOT NULL,
    parent_comment_id integer,
    text character varying(250) NOT NULL
);


--
-- Name: media_news_comment_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

CREATE SEQUENCE public.media_news_comment_id_seq
    AS integer
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: media_news_comment_id_seq; Type: SEQUENCE OWNED BY; Schema: public; Owner: -
--

ALTER SEQUENCE public.media_news_comment_id_seq OWNED BY public.media_news_comment.id;


--
-- Name: feed_post_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

CREATE SEQUENCE public.feed_post_id_seq
    AS integer
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: feed_post_id_seq; Type: SEQUENCE OWNED BY; Schema: public; Owner: -
--

ALTER SEQUENCE public.feed_post_id_seq OWNED BY public.feed_post.id;


--
-- Name: film; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.film (
    id integer NOT NULL,
    kinopoisk_id integer NOT NULL,
    title character varying(255) NOT NULL,
    year integer,
    poster_url character varying(2048),
    created_at timestamp without time zone DEFAULT now() NOT NULL,
    genres json NOT NULL,
    short_description text,
    description text,
    countries json DEFAULT '[]'::json NOT NULL,
    primary_director_kinopoisk_id integer,
    primary_director_name character varying(255),
    franchise_key character varying(64),
    imdb_id character varying(16),
    tmdb_id integer,
    primary_director_tmdb_id integer,
    tmdb_detail_snapshot_json json,
    tmdb_synced_at timestamp without time zone,
    primary_director_poster_url character varying(2048),
    film_length integer,
    slogan text,
    rating_kinopoisk double precision,
    rating_imdb double precision,
    rating_age_limits character varying(16)
);


--
-- Name: film_actor; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.film_actor (
    film_id integer NOT NULL,
    person_id integer NOT NULL,
    billing_order smallint NOT NULL,
    role character varying(512),
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    id integer NOT NULL,
    CONSTRAINT ck_film_actor_billing_order_range CHECK ((billing_order >= 1))
);


--
-- Name: film_actor_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

CREATE SEQUENCE public.film_actor_id_seq
    AS integer
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: film_actor_id_seq; Type: SEQUENCE OWNED BY; Schema: public; Owner: -
--

ALTER SEQUENCE public.film_actor_id_seq OWNED BY public.film_actor.id;


--
-- Name: film_award_badge; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.film_award_badge (
    film_id integer NOT NULL,
    kind character varying(32) NOT NULL,
    ceremony_year integer NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    id integer NOT NULL
);


--
-- Name: film_award_badge_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

CREATE SEQUENCE public.film_award_badge_id_seq
    AS integer
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: film_award_badge_id_seq; Type: SEQUENCE OWNED BY; Schema: public; Owner: -
--

ALTER SEQUENCE public.film_award_badge_id_seq OWNED BY public.film_award_badge.id;


--
-- Name: film_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

CREATE SEQUENCE public.film_id_seq
    AS integer
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: film_id_seq; Type: SEQUENCE OWNED BY; Schema: public; Owner: -
--

ALTER SEQUENCE public.film_id_seq OWNED BY public.film.id;


--
-- Name: game; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.game (
    id integer NOT NULL,
    created_at timestamp without time zone DEFAULT now() NOT NULL,
    rawg_id integer NOT NULL,
    slug character varying(255),
    name character varying(512),
    name_original character varying(512),
    released character varying(32),
    tba boolean,
    background_image character varying(2048),
    background_image_additional character varying(2048),
    description text,
    website character varying(2048),
    rating double precision,
    rating_top integer,
    ratings_count integer,
    metacritic integer,
    platforms_json json,
    esrb_rating_json json,
    ratings_json json,
    added_by_status_json json,
    metacritic_platforms_json json,
    reactions_json json,
    alternative_names_json json,
    raw_search_snapshot json,
    raw_detail_snapshot json,
    search_synced_at timestamp without time zone,
    detail_synced_at timestamp without time zone
);


--
-- Name: game_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

CREATE SEQUENCE public.game_id_seq
    AS integer
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: game_id_seq; Type: SEQUENCE OWNED BY; Schema: public; Owner: -
--

ALTER SEQUENCE public.game_id_seq OWNED BY public.game.id;


--
-- Name: gate_access_request; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.gate_access_request (
    id uuid NOT NULL,
    telegram_user_id bigint NOT NULL,
    username character varying(255),
    first_name character varying(255),
    last_name character varying(255),
    photo_url character varying(2048),
    language_code character varying(32),
    cool_requested_at timestamp with time zone,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL
);


--
-- Name: monthly_recap_nudge_state; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.monthly_recap_nudge_state (
    id integer NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    user_id uuid NOT NULL,
    year integer NOT NULL,
    month integer NOT NULL,
    sent_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL
);


--
-- Name: monthly_recap_nudge_state_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

CREATE SEQUENCE public.monthly_recap_nudge_state_id_seq
    AS integer
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: monthly_recap_nudge_state_id_seq; Type: SEQUENCE OWNED BY; Schema: public; Owner: -
--

ALTER SEQUENCE public.monthly_recap_nudge_state_id_seq OWNED BY public.monthly_recap_nudge_state.id;


--
-- Name: movie_card_comment_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

CREATE SEQUENCE public.movie_card_comment_id_seq
    AS integer
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: movie_card_comment_id_seq; Type: SEQUENCE OWNED BY; Schema: public; Owner: -
--

ALTER SEQUENCE public.movie_card_comment_id_seq OWNED BY public.card_comment.id;


--
-- Name: user_card; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.user_card (
    user_id uuid CONSTRAINT movie_card_user_id_not_null NOT NULL,
    film_id integer,
    rating double precision CONSTRAINT movie_card_rating_not_null NOT NULL,
    company character varying(32) CONSTRAINT movie_card_company_not_null NOT NULL,
    mood_before character varying(32) CONSTRAINT movie_card_mood_before_not_null NOT NULL,
    mood_after character varying(32) CONSTRAINT movie_card_mood_after_not_null NOT NULL,
    updated_at timestamp with time zone DEFAULT now() CONSTRAINT movie_card_updated_at_not_null NOT NULL,
    created_at timestamp without time zone DEFAULT now() CONSTRAINT movie_card_created_at_not_null NOT NULL,
    id integer CONSTRAINT movie_card_id_not_null NOT NULL,
    is_favorite boolean DEFAULT false CONSTRAINT movie_card_is_favorite_not_null NOT NULL,
    favorite_marked_at timestamp with time zone,
    watch_note text CONSTRAINT movie_card_watch_note_not_null NOT NULL,
    catalog_item_id integer,
    display_title character varying(255),
    display_cover_url character varying(2048),
    display_summary text,
    source_url character varying(2048),
    provider character varying(64) CONSTRAINT movie_card_provider_not_null NOT NULL,
    external_id character varying(255),
    user_card_category_id integer CONSTRAINT movie_card_user_card_category_id_not_null NOT NULL,
    audio_url character varying(2048),
    is_planned boolean DEFAULT false NOT NULL,
    completed_at timestamp with time zone
);


--
-- Name: movie_card_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

CREATE SEQUENCE public.movie_card_id_seq
    AS integer
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: movie_card_id_seq; Type: SEQUENCE OWNED BY; Schema: public; Owner: -
--

ALTER SEQUENCE public.movie_card_id_seq OWNED BY public.user_card.id;


--
-- Name: movie_card_tag_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

CREATE SEQUENCE public.movie_card_tag_id_seq
    AS integer
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: movie_card_tag_id_seq; Type: SEQUENCE OWNED BY; Schema: public; Owner: -
--

ALTER SEQUENCE public.movie_card_tag_id_seq OWNED BY public.card_tag.id;


--
-- Name: person; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.person (
    kinopoisk_id integer NOT NULL,
    name character varying(255) NOT NULL,
    poster_url character varying(2048),
    updated_at timestamp with time zone,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    id integer NOT NULL
);


--
-- Name: person_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

CREATE SEQUENCE public.person_id_seq
    AS integer
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: person_id_seq; Type: SEQUENCE OWNED BY; Schema: public; Owner: -
--

ALTER SEQUENCE public.person_id_seq OWNED BY public.person.id;


--
-- Name: personal_digest_delivery_state; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.personal_digest_delivery_state (
    id integer NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    user_id uuid NOT NULL,
    period character varying(8) NOT NULL,
    period_key character varying(16) NOT NULL,
    sent_at timestamp with time zone DEFAULT now() NOT NULL,
    payload_hash character varying(64),
    updated_at timestamp with time zone DEFAULT now() NOT NULL
);


--
-- Name: TABLE personal_digest_delivery_state; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON TABLE public.personal_digest_delivery_state IS 'Idempotent personal digest sends (week|month)';


--
-- Name: personal_digest_delivery_state_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

CREATE SEQUENCE public.personal_digest_delivery_state_id_seq
    AS integer
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: personal_digest_delivery_state_id_seq; Type: SEQUENCE OWNED BY; Schema: public; Owner: -
--

ALTER SEQUENCE public.personal_digest_delivery_state_id_seq OWNED BY public.personal_digest_delivery_state.id;


--
-- Name: reaction_type; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.reaction_type (
    image_url character varying(2048) NOT NULL,
    created_at timestamp without time zone DEFAULT now() NOT NULL,
    id integer NOT NULL,
    category_slug character varying(120) NOT NULL,
    asset_key character varying(512) NOT NULL,
    shortcode character varying(64)
);


--
-- Name: reaction_type_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

CREATE SEQUENCE public.reaction_type_id_seq
    AS integer
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: reaction_type_id_seq; Type: SEQUENCE OWNED BY; Schema: public; Owner: -
--

ALTER SEQUENCE public.reaction_type_id_seq OWNED BY public.reaction_type.id;


--
-- Name: subscribed_activity_digest_state; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.subscribed_activity_digest_state (
    id integer NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    recipient_user_id uuid NOT NULL,
    last_digest_sent_at timestamp with time zone,
    last_digest_window_start timestamp with time zone,
    last_digest_window_end timestamp with time zone,
    last_digest_payload_hash character varying(64),
    last_successful_delivery_at timestamp with time zone,
    last_processed_at timestamp with time zone,
    failed_attempts integer DEFAULT 0 NOT NULL,
    last_error_at timestamp with time zone,
    updated_at timestamp with time zone DEFAULT now() NOT NULL
);


--
-- Name: subscribed_activity_digest_state_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

CREATE SEQUENCE public.subscribed_activity_digest_state_id_seq
    AS integer
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: subscribed_activity_digest_state_id_seq; Type: SEQUENCE OWNED BY; Schema: public; Owner: -
--

ALTER SEQUENCE public.subscribed_activity_digest_state_id_seq OWNED BY public.subscribed_activity_digest_state.id;


--
-- Name: taste_quiz_invite; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.taste_quiz_invite (
    id uuid NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    owner_user_id uuid NOT NULL,
    token character varying(64) NOT NULL,
    expires_at timestamp with time zone NOT NULL
);


--
-- Name: taste_quiz_pair_progress; Type: TABLE; Schema: public; Owner: -
--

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


--
-- Name: taste_quiz_session; Type: TABLE; Schema: public; Owner: -
--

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


--
-- Name: taste_quiz_session_card; Type: TABLE; Schema: public; Owner: -
--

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


--
-- Name: user; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public."user" (
    id uuid NOT NULL,
    telegram_user_id bigint NOT NULL,
    username character varying(255),
    first_name character varying(255),
    last_name character varying(255),
    photo_url character varying(2048),
    profile_slug character varying(32) NOT NULL,
    display_name character varying(120),
    bio character varying(500),
    language_code character varying(32),
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    created_at timestamp without time zone DEFAULT now() NOT NULL
);


--
-- Name: user_achievement; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.user_achievement (
    user_id uuid NOT NULL,
    achievement_id integer NOT NULL,
    unlocked_at timestamp with time zone DEFAULT now() NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    unlock_context json,
    notified_at timestamp with time zone,
    id integer NOT NULL
);


--
-- Name: user_achievement_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

CREATE SEQUENCE public.user_achievement_id_seq
    AS integer
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: user_achievement_id_seq; Type: SEQUENCE OWNED BY; Schema: public; Owner: -
--

ALTER SEQUENCE public.user_achievement_id_seq OWNED BY public.user_achievement.id;


--
-- Name: user_achievement_pin; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.user_achievement_pin (
    user_id uuid NOT NULL,
    achievement_id integer NOT NULL,
    slot_index smallint NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    id integer NOT NULL
);


--
-- Name: user_achievement_pin_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

CREATE SEQUENCE public.user_achievement_pin_id_seq
    AS integer
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: user_achievement_pin_id_seq; Type: SEQUENCE OWNED BY; Schema: public; Owner: -
--

ALTER SEQUENCE public.user_achievement_pin_id_seq OWNED BY public.user_achievement_pin.id;


--
-- Name: user_card_category; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.user_card_category (
    id integer NOT NULL,
    created_at timestamp without time zone DEFAULT now() NOT NULL,
    user_id uuid NOT NULL,
    name character varying(120) NOT NULL
);


--
-- Name: user_card_category_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

CREATE SEQUENCE public.user_card_category_id_seq
    AS integer
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: user_card_category_id_seq; Type: SEQUENCE OWNED BY; Schema: public; Owner: -
--

ALTER SEQUENCE public.user_card_category_id_seq OWNED BY public.user_card_category.id;


--
-- Name: user_collection_pin; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.user_collection_pin (
    user_id uuid NOT NULL,
    collection_id integer NOT NULL,
    sort_order integer DEFAULT 0 NOT NULL,
    pinned_at timestamp with time zone DEFAULT now() NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    id integer NOT NULL
);


--
-- Name: user_collection_pin_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

CREATE SEQUENCE public.user_collection_pin_id_seq
    AS integer
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: user_collection_pin_id_seq; Type: SEQUENCE OWNED BY; Schema: public; Owner: -
--

ALTER SEQUENCE public.user_collection_pin_id_seq OWNED BY public.user_collection_pin.id;


--
-- Name: user_collection_progress; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.user_collection_progress (
    user_id uuid NOT NULL,
    collection_id integer NOT NULL,
    rated_count integer DEFAULT 0 NOT NULL,
    total_count integer DEFAULT 0 NOT NULL,
    completed_at timestamp with time zone,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    id integer NOT NULL
);


--
-- Name: user_collection_progress_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

CREATE SEQUENCE public.user_collection_progress_id_seq
    AS integer
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: user_collection_progress_id_seq; Type: SEQUENCE OWNED BY; Schema: public; Owner: -
--

ALTER SEQUENCE public.user_collection_progress_id_seq OWNED BY public.user_collection_progress.id;


--
-- Name: user_reaction; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.user_reaction (
    user_id uuid NOT NULL,
    reaction_type_id integer NOT NULL,
    target_kind character varying(32) NOT NULL,
    target_id integer NOT NULL,
    created_at timestamp without time zone DEFAULT now() NOT NULL,
    id integer NOT NULL
);


--
-- Name: user_reaction_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

CREATE SEQUENCE public.user_reaction_id_seq
    AS integer
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: user_reaction_id_seq; Type: SEQUENCE OWNED BY; Schema: public; Owner: -
--

ALTER SEQUENCE public.user_reaction_id_seq OWNED BY public.user_reaction.id;


--
-- Name: user_subscription; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.user_subscription (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    follower_user_id uuid NOT NULL,
    following_user_id uuid NOT NULL,
    created_at timestamp without time zone DEFAULT now() NOT NULL,
    CONSTRAINT ck_no_self_subscription CHECK ((follower_user_id <> following_user_id))
);


--
-- Name: watch_party; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.watch_party (
    id uuid NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    invite_slug character varying(32) NOT NULL,
    host_user_id uuid NOT NULL,
    film_id integer NOT NULL,
    playback_iframe_url character varying(2048) NOT NULL,
    playback_expires_at timestamp with time zone NOT NULL,
    status character varying(16) DEFAULT 'active'::character varying NOT NULL,
    max_members integer,
    playback_state jsonb NOT NULL,
    ended_at timestamp with time zone
);


--
-- Name: watch_party_member; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.watch_party_member (
    id integer NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    party_id uuid NOT NULL,
    user_id uuid NOT NULL,
    role character varying(8) NOT NULL,
    status character varying(8) DEFAULT 'active'::character varying NOT NULL,
    last_seen_at timestamp with time zone DEFAULT now() NOT NULL,
    joined_at timestamp with time zone DEFAULT now() NOT NULL
);


--
-- Name: watch_party_member_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

CREATE SEQUENCE public.watch_party_member_id_seq
    AS integer
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: watch_party_member_id_seq; Type: SEQUENCE OWNED BY; Schema: public; Owner: -
--

ALTER SEQUENCE public.watch_party_member_id_seq OWNED BY public.watch_party_member.id;


--
-- Name: watch_party_watch_session_link; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.watch_party_watch_session_link (
    id bigint NOT NULL,
    watch_session_id uuid NOT NULL,
    watch_party_id uuid NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL
);


--
-- Name: watch_party_watch_session_link_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

CREATE SEQUENCE public.watch_party_watch_session_link_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: watch_party_watch_session_link_id_seq; Type: SEQUENCE OWNED BY; Schema: public; Owner: -
--

ALTER SEQUENCE public.watch_party_watch_session_link_id_seq OWNED BY public.watch_party_watch_session_link.id;


--
-- Name: watch_session; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.watch_session (
    id uuid NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    initiator_user_id uuid NOT NULL,
    anchor_film_id integer,
    anchor_catalog_item_id integer,
    participant_user_ids json DEFAULT '[]'::json NOT NULL,
    status character varying(16) DEFAULT 'planned'::character varying NOT NULL,
    source_watchlist_entry_id integer,
    first_rated_at timestamp with time zone,
    nudge_sent_at timestamp with time zone,
    feed_post_id integer,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT ck_watch_session_exactly_one_anchor CHECK ((((anchor_film_id IS NOT NULL) AND (anchor_catalog_item_id IS NULL)) OR ((anchor_film_id IS NULL) AND (anchor_catalog_item_id IS NOT NULL))))
);


--
-- Name: watchlist_entry; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.watchlist_entry (
    user_id uuid NOT NULL,
    card_id character varying(128) NOT NULL,
    provider_meta json NOT NULL,
    watch_tag character varying(32) NOT NULL,
    watch_with_user_id uuid,
    updated_at timestamp with time zone DEFAULT now(),
    created_at timestamp without time zone DEFAULT now() NOT NULL,
    id integer NOT NULL,
    watch_with_user_ids json DEFAULT '[]'::json NOT NULL
);


--
-- Name: watchlist_entry_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

CREATE SEQUENCE public.watchlist_entry_id_seq
    AS integer
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: watchlist_entry_id_seq; Type: SEQUENCE OWNED BY; Schema: public; Owner: -
--

ALTER SEQUENCE public.watchlist_entry_id_seq OWNED BY public.watchlist_entry.id;


--
-- Name: weekly_controversy_state; Type: TABLE; Schema: public; Owner: -
--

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


--
-- Name: weekly_controversy_state_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

CREATE SEQUENCE public.weekly_controversy_state_id_seq
    AS integer
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: weekly_controversy_state_id_seq; Type: SEQUENCE OWNED BY; Schema: public; Owner: -
--

ALTER SEQUENCE public.weekly_controversy_state_id_seq OWNED BY public.weekly_controversy_state.id;


--
-- Name: year_recap_snapshot_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

CREATE SEQUENCE public.year_recap_snapshot_id_seq
    AS integer
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: year_recap_snapshot; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.year_recap_snapshot (
    id integer NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    user_id uuid NOT NULL,
    year integer NOT NULL,
    payload jsonb NOT NULL,
    payload_version integer DEFAULT 1 NOT NULL,
    computed_at timestamp with time zone DEFAULT now() NOT NULL,
    is_final boolean DEFAULT false NOT NULL,
    is_hidden boolean DEFAULT false NOT NULL,
    library_listed_at timestamp with time zone
);


--
-- Name: year_recap_snapshot_id_seq; Type: SEQUENCE OWNED BY; Schema: public; Owner: -
--

ALTER SEQUENCE public.year_recap_snapshot_id_seq OWNED BY public.year_recap_snapshot.id;


--
-- Name: achievement id; Type: DEFAULT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.achievement ALTER COLUMN id SET DEFAULT nextval('public.achievement_id_seq'::regclass);


--
-- Name: card_comment id; Type: DEFAULT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.card_comment ALTER COLUMN id SET DEFAULT nextval('public.movie_card_comment_id_seq'::regclass);


--
-- Name: card_tag id; Type: DEFAULT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.card_tag ALTER COLUMN id SET DEFAULT nextval('public.movie_card_tag_id_seq'::regclass);


--
-- Name: catalog_item id; Type: DEFAULT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.catalog_item ALTER COLUMN id SET DEFAULT nextval('public.catalog_item_id_seq'::regclass);


--
-- Name: collection id; Type: DEFAULT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.collection ALTER COLUMN id SET DEFAULT nextval('public.collection_id_seq'::regclass);


--
-- Name: collection_film id; Type: DEFAULT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.collection_film ALTER COLUMN id SET DEFAULT nextval('public.collection_film_id_seq'::regclass);


--
-- Name: feed_post id; Type: DEFAULT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.feed_post ALTER COLUMN id SET DEFAULT nextval('public.feed_post_id_seq'::regclass);


--
-- Name: feed_post_comment id; Type: DEFAULT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.feed_post_comment ALTER COLUMN id SET DEFAULT nextval('public.feed_post_comment_id_seq'::regclass);


--
-- Name: media_news_comment id; Type: DEFAULT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.media_news_comment ALTER COLUMN id SET DEFAULT nextval('public.media_news_comment_id_seq'::regclass);


--
-- Name: film id; Type: DEFAULT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.film ALTER COLUMN id SET DEFAULT nextval('public.film_id_seq'::regclass);


--
-- Name: film_actor id; Type: DEFAULT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.film_actor ALTER COLUMN id SET DEFAULT nextval('public.film_actor_id_seq'::regclass);


--
-- Name: film_award_badge id; Type: DEFAULT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.film_award_badge ALTER COLUMN id SET DEFAULT nextval('public.film_award_badge_id_seq'::regclass);


--
-- Name: game id; Type: DEFAULT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.game ALTER COLUMN id SET DEFAULT nextval('public.game_id_seq'::regclass);


--
-- Name: monthly_recap_nudge_state id; Type: DEFAULT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.monthly_recap_nudge_state ALTER COLUMN id SET DEFAULT nextval('public.monthly_recap_nudge_state_id_seq'::regclass);


--
-- Name: person id; Type: DEFAULT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.person ALTER COLUMN id SET DEFAULT nextval('public.person_id_seq'::regclass);


--
-- Name: personal_digest_delivery_state id; Type: DEFAULT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.personal_digest_delivery_state ALTER COLUMN id SET DEFAULT nextval('public.personal_digest_delivery_state_id_seq'::regclass);


--
-- Name: reaction_type id; Type: DEFAULT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.reaction_type ALTER COLUMN id SET DEFAULT nextval('public.reaction_type_id_seq'::regclass);


--
-- Name: subscribed_activity_digest_state id; Type: DEFAULT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.subscribed_activity_digest_state ALTER COLUMN id SET DEFAULT nextval('public.subscribed_activity_digest_state_id_seq'::regclass);


--
-- Name: user_achievement id; Type: DEFAULT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.user_achievement ALTER COLUMN id SET DEFAULT nextval('public.user_achievement_id_seq'::regclass);


--
-- Name: user_achievement_pin id; Type: DEFAULT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.user_achievement_pin ALTER COLUMN id SET DEFAULT nextval('public.user_achievement_pin_id_seq'::regclass);


--
-- Name: user_card id; Type: DEFAULT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.user_card ALTER COLUMN id SET DEFAULT nextval('public.movie_card_id_seq'::regclass);


--
-- Name: user_card_category id; Type: DEFAULT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.user_card_category ALTER COLUMN id SET DEFAULT nextval('public.user_card_category_id_seq'::regclass);


--
-- Name: user_collection_pin id; Type: DEFAULT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.user_collection_pin ALTER COLUMN id SET DEFAULT nextval('public.user_collection_pin_id_seq'::regclass);


--
-- Name: user_collection_progress id; Type: DEFAULT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.user_collection_progress ALTER COLUMN id SET DEFAULT nextval('public.user_collection_progress_id_seq'::regclass);


--
-- Name: user_reaction id; Type: DEFAULT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.user_reaction ALTER COLUMN id SET DEFAULT nextval('public.user_reaction_id_seq'::regclass);


--
-- Name: watch_party_member id; Type: DEFAULT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.watch_party_member ALTER COLUMN id SET DEFAULT nextval('public.watch_party_member_id_seq'::regclass);


--
-- Name: watch_party_watch_session_link id; Type: DEFAULT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.watch_party_watch_session_link ALTER COLUMN id SET DEFAULT nextval('public.watch_party_watch_session_link_id_seq'::regclass);


--
-- Name: watchlist_entry id; Type: DEFAULT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.watchlist_entry ALTER COLUMN id SET DEFAULT nextval('public.watchlist_entry_id_seq'::regclass);


--
-- Name: weekly_controversy_state id; Type: DEFAULT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.weekly_controversy_state ALTER COLUMN id SET DEFAULT nextval('public.weekly_controversy_state_id_seq'::regclass);


--
-- Name: year_recap_snapshot id; Type: DEFAULT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.year_recap_snapshot ALTER COLUMN id SET DEFAULT nextval('public.year_recap_snapshot_id_seq'::regclass);


--
-- Name: achievement achievement_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.achievement
    ADD CONSTRAINT achievement_pkey PRIMARY KEY (id);


--
-- Name: alembic_version alembic_version_pkc; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.alembic_version
    ADD CONSTRAINT alembic_version_pkc PRIMARY KEY (version_num);


--
-- Name: catalog_item catalog_item_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.catalog_item
    ADD CONSTRAINT catalog_item_pkey PRIMARY KEY (id);


--
-- Name: collection_film collection_film_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.collection_film
    ADD CONSTRAINT collection_film_pkey PRIMARY KEY (id);


--
-- Name: collection collection_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.collection
    ADD CONSTRAINT collection_pkey PRIMARY KEY (id);


--
-- Name: collection collection_slug_key; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.collection
    ADD CONSTRAINT collection_slug_key UNIQUE (slug);


--
-- Name: feed_post_comment feed_post_comment_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.feed_post_comment
    ADD CONSTRAINT feed_post_comment_pkey PRIMARY KEY (id);


--
-- Name: media_news_comment media_news_comment_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.media_news_comment
    ADD CONSTRAINT media_news_comment_pkey PRIMARY KEY (id);


--
-- Name: feed_post feed_post_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.feed_post
    ADD CONSTRAINT feed_post_pkey PRIMARY KEY (id);


--
-- Name: film_actor film_actor_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.film_actor
    ADD CONSTRAINT film_actor_pkey PRIMARY KEY (id);


--
-- Name: film_award_badge film_award_badge_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.film_award_badge
    ADD CONSTRAINT film_award_badge_pkey PRIMARY KEY (id);


--
-- Name: film film_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.film
    ADD CONSTRAINT film_pkey PRIMARY KEY (id);


--
-- Name: game game_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.game
    ADD CONSTRAINT game_pkey PRIMARY KEY (id);


--
-- Name: gate_access_request gate_access_request_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.gate_access_request
    ADD CONSTRAINT gate_access_request_pkey PRIMARY KEY (id);


--
-- Name: monthly_recap_nudge_state monthly_recap_nudge_state_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.monthly_recap_nudge_state
    ADD CONSTRAINT monthly_recap_nudge_state_pkey PRIMARY KEY (id);


--
-- Name: card_comment movie_card_comment_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.card_comment
    ADD CONSTRAINT movie_card_comment_pkey PRIMARY KEY (id);


--
-- Name: user_card movie_card_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.user_card
    ADD CONSTRAINT movie_card_pkey PRIMARY KEY (id);


--
-- Name: card_tag movie_card_tag_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.card_tag
    ADD CONSTRAINT movie_card_tag_pkey PRIMARY KEY (id);


--
-- Name: person person_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.person
    ADD CONSTRAINT person_pkey PRIMARY KEY (id);


--
-- Name: personal_digest_delivery_state personal_digest_delivery_state_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.personal_digest_delivery_state
    ADD CONSTRAINT personal_digest_delivery_state_pkey PRIMARY KEY (id);


--
-- Name: reaction_type reaction_type_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.reaction_type
    ADD CONSTRAINT reaction_type_pkey PRIMARY KEY (id);


--
-- Name: subscribed_activity_digest_state subscribed_activity_digest_state_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.subscribed_activity_digest_state
    ADD CONSTRAINT subscribed_activity_digest_state_pkey PRIMARY KEY (id);


--
-- Name: taste_quiz_invite taste_quiz_invite_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.taste_quiz_invite
    ADD CONSTRAINT taste_quiz_invite_pkey PRIMARY KEY (id);


--
-- Name: taste_quiz_invite taste_quiz_invite_token_key; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.taste_quiz_invite
    ADD CONSTRAINT taste_quiz_invite_token_key UNIQUE (token);


--
-- Name: taste_quiz_pair_progress taste_quiz_pair_progress_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.taste_quiz_pair_progress
    ADD CONSTRAINT taste_quiz_pair_progress_pkey PRIMARY KEY (id);


--
-- Name: taste_quiz_session_card taste_quiz_session_card_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.taste_quiz_session_card
    ADD CONSTRAINT taste_quiz_session_card_pkey PRIMARY KEY (id);


--
-- Name: taste_quiz_session taste_quiz_session_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.taste_quiz_session
    ADD CONSTRAINT taste_quiz_session_pkey PRIMARY KEY (id);


--
-- Name: achievement uq_achievement_collection_slug; Type: CONSTRAINT; Schema: public; Owner: -
--

--
-- Name: achievement uq_achievement_slug; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.achievement
    ADD CONSTRAINT uq_achievement_slug UNIQUE (slug);


--
-- Name: card_tag uq_card_tag_card_id_tag; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.card_tag
    ADD CONSTRAINT uq_card_tag_card_id_tag UNIQUE (card_id, tag);


--
-- Name: catalog_item uq_catalog_item_provider_external; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.catalog_item
    ADD CONSTRAINT uq_catalog_item_provider_external UNIQUE (provider, external_id);


--
-- Name: collection_film uq_collection_film_collection_film; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.collection_film
    ADD CONSTRAINT uq_collection_film_collection_film UNIQUE (collection_id, film_id);


--
-- Name: film_actor uq_film_actor_film_billing_order; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.film_actor
    ADD CONSTRAINT uq_film_actor_film_billing_order UNIQUE (film_id, billing_order);


--
-- Name: film_actor uq_film_actor_film_person; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.film_actor
    ADD CONSTRAINT uq_film_actor_film_person UNIQUE (film_id, person_id);


--
-- Name: film_award_badge uq_film_award_badge_film_kind_year; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.film_award_badge
    ADD CONSTRAINT uq_film_award_badge_film_kind_year UNIQUE (film_id, kind, ceremony_year);


--
-- Name: game uq_game_rawg_id; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.game
    ADD CONSTRAINT uq_game_rawg_id UNIQUE (rawg_id);


--
-- Name: gate_access_request uq_gate_access_request_telegram_user_id; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.gate_access_request
    ADD CONSTRAINT uq_gate_access_request_telegram_user_id UNIQUE (telegram_user_id);


--
-- Name: monthly_recap_nudge_state uq_monthly_recap_nudge_user_month; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.monthly_recap_nudge_state
    ADD CONSTRAINT uq_monthly_recap_nudge_user_month UNIQUE (user_id, year, month);


--
-- Name: person uq_person_kinopoisk_id; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.person
    ADD CONSTRAINT uq_person_kinopoisk_id UNIQUE (kinopoisk_id);


--
-- Name: personal_digest_delivery_state uq_personal_digest_delivery_user_period_key; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.personal_digest_delivery_state
    ADD CONSTRAINT uq_personal_digest_delivery_user_period_key UNIQUE (user_id, period, period_key);


--
-- Name: reaction_type uq_reaction_type_asset_key; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.reaction_type
    ADD CONSTRAINT uq_reaction_type_asset_key UNIQUE (asset_key);


--
-- Name: reaction_type uq_reaction_type_shortcode; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.reaction_type
    ADD CONSTRAINT uq_reaction_type_shortcode UNIQUE (shortcode);


--
-- Name: subscribed_activity_digest_state uq_subscribed_activity_digest_state_recipient; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.subscribed_activity_digest_state
    ADD CONSTRAINT uq_subscribed_activity_digest_state_recipient UNIQUE (recipient_user_id);


--
-- Name: taste_quiz_pair_progress uq_taste_quiz_pair_progress; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.taste_quiz_pair_progress
    ADD CONSTRAINT uq_taste_quiz_pair_progress UNIQUE (guesser_user_id, owner_user_id);


--
-- Name: user_achievement_pin uq_user_achievement_pin_user_achievement; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.user_achievement_pin
    ADD CONSTRAINT uq_user_achievement_pin_user_achievement UNIQUE (user_id, achievement_id);


--
-- Name: user_achievement_pin uq_user_achievement_pin_user_slot; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.user_achievement_pin
    ADD CONSTRAINT uq_user_achievement_pin_user_slot UNIQUE (user_id, slot_index);


--
-- Name: user_achievement uq_user_achievement_user_achievement; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.user_achievement
    ADD CONSTRAINT uq_user_achievement_user_achievement UNIQUE (user_id, achievement_id);


--
-- Name: user_card_category uq_user_card_category_user_name; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.user_card_category
    ADD CONSTRAINT uq_user_card_category_user_name UNIQUE (user_id, name);


--
-- Name: user_collection_pin uq_user_collection_pin_user_collection; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.user_collection_pin
    ADD CONSTRAINT uq_user_collection_pin_user_collection UNIQUE (user_id, collection_id);


--
-- Name: user_collection_progress uq_user_collection_progress_user_collection; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.user_collection_progress
    ADD CONSTRAINT uq_user_collection_progress_user_collection UNIQUE (user_id, collection_id);


--
-- Name: user_reaction uq_user_reaction_user_target_kind_type; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.user_reaction
    ADD CONSTRAINT uq_user_reaction_user_target_kind_type UNIQUE (user_id, target_kind, target_id, reaction_type_id);


--
-- Name: user_subscription uq_user_subscription_pair; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.user_subscription
    ADD CONSTRAINT uq_user_subscription_pair UNIQUE (follower_user_id, following_user_id);


--
-- Name: watch_party uq_watch_party_invite_slug; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.watch_party
    ADD CONSTRAINT uq_watch_party_invite_slug UNIQUE (invite_slug);


--
-- Name: watch_party_member uq_watch_party_member_party_user; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.watch_party_member
    ADD CONSTRAINT uq_watch_party_member_party_user UNIQUE (party_id, user_id);


--
-- Name: watch_party_watch_session_link uq_watch_party_watch_session_link_session; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.watch_party_watch_session_link
    ADD CONSTRAINT uq_watch_party_watch_session_link_session UNIQUE (watch_session_id);


--
-- Name: weekly_controversy_state uq_weekly_controversy_state_user_week; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.weekly_controversy_state
    ADD CONSTRAINT uq_weekly_controversy_state_user_week UNIQUE (user_id, week_start);


--
-- Name: year_recap_snapshot uq_year_recap_snapshot_user_year; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.year_recap_snapshot
    ADD CONSTRAINT uq_year_recap_snapshot_user_year UNIQUE (user_id, year);


--
-- Name: user_achievement_pin user_achievement_pin_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.user_achievement_pin
    ADD CONSTRAINT user_achievement_pin_pkey PRIMARY KEY (id);


--
-- Name: user_achievement user_achievement_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.user_achievement
    ADD CONSTRAINT user_achievement_pkey PRIMARY KEY (id);


--
-- Name: user_card_category user_card_category_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.user_card_category
    ADD CONSTRAINT user_card_category_pkey PRIMARY KEY (id);


--
-- Name: user_collection_pin user_collection_pin_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.user_collection_pin
    ADD CONSTRAINT user_collection_pin_pkey PRIMARY KEY (id);


--
-- Name: user_collection_progress user_collection_progress_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.user_collection_progress
    ADD CONSTRAINT user_collection_progress_pkey PRIMARY KEY (id);


--
-- Name: user user_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public."user"
    ADD CONSTRAINT user_pkey PRIMARY KEY (id);


--
-- Name: user_reaction user_reaction_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.user_reaction
    ADD CONSTRAINT user_reaction_pkey PRIMARY KEY (id);


--
-- Name: user_subscription user_subscription_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.user_subscription
    ADD CONSTRAINT user_subscription_pkey PRIMARY KEY (id);


--
-- Name: watch_party_member watch_party_member_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.watch_party_member
    ADD CONSTRAINT watch_party_member_pkey PRIMARY KEY (id);


--
-- Name: watch_party watch_party_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.watch_party
    ADD CONSTRAINT watch_party_pkey PRIMARY KEY (id);


--
-- Name: watch_party_watch_session_link watch_party_watch_session_link_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.watch_party_watch_session_link
    ADD CONSTRAINT watch_party_watch_session_link_pkey PRIMARY KEY (id);


--
-- Name: watch_session watch_session_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.watch_session
    ADD CONSTRAINT watch_session_pkey PRIMARY KEY (id);


--
-- Name: watchlist_entry watchlist_entry_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.watchlist_entry
    ADD CONSTRAINT watchlist_entry_pkey PRIMARY KEY (id);


--
-- Name: weekly_controversy_state weekly_controversy_state_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.weekly_controversy_state
    ADD CONSTRAINT weekly_controversy_state_pkey PRIMARY KEY (id);


--
-- Name: year_recap_snapshot year_recap_snapshot_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.year_recap_snapshot
    ADD CONSTRAINT year_recap_snapshot_pkey PRIMARY KEY (id);


--
-- Name: ix_achievement_collection_slug; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX ix_achievement_collection_slug ON public.achievement USING btree (collection_slug);


--
-- Name: ix_achievement_family_slug; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX ix_achievement_family_slug ON public.achievement USING btree (family_slug);


--
-- Name: ix_achievement_kind; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX ix_achievement_kind ON public.achievement USING btree (kind);


--
-- Name: ix_achievement_slug; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX ix_achievement_slug ON public.achievement USING btree (slug);


--
-- Name: uq_achievement_collection_slug_partial; Type: INDEX; Schema: public; Owner: -
--

CREATE UNIQUE INDEX uq_achievement_collection_slug_partial ON public.achievement USING btree (collection_slug) WHERE (collection_slug IS NOT NULL);


--
-- Name: ix_card_comment_card_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX ix_card_comment_card_id ON public.card_comment USING btree (card_id);


--
-- Name: ix_card_comment_card_parent_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX ix_card_comment_card_parent_id ON public.card_comment USING btree (card_id, parent_comment_id, id);


--
-- Name: ix_card_comment_parent_comment_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX ix_card_comment_parent_comment_id ON public.card_comment USING btree (parent_comment_id);


--
-- Name: ix_card_comment_user_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX ix_card_comment_user_id ON public.card_comment USING btree (user_id);


--
-- Name: ix_card_tag_card_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX ix_card_tag_card_id ON public.card_tag USING btree (card_id);


--
-- Name: ix_catalog_item_film_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX ix_catalog_item_film_id ON public.catalog_item USING btree (film_id);


--
-- Name: ix_catalog_item_game_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX ix_catalog_item_game_id ON public.catalog_item USING btree (game_id);


--
-- Name: ix_catalog_item_provider; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX ix_catalog_item_provider ON public.catalog_item USING btree (provider);


--
-- Name: ix_collection_film_collection_id_sort_order; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX ix_collection_film_collection_id_sort_order ON public.collection_film USING btree (collection_id, sort_order);


--
-- Name: ix_collection_slug; Type: INDEX; Schema: public; Owner: -
--

CREATE UNIQUE INDEX ix_collection_slug ON public.collection USING btree (slug);


--
-- Name: ix_feed_post_comment_feed_post_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX ix_feed_post_comment_feed_post_id ON public.feed_post_comment USING btree (feed_post_id);


--
-- Name: ix_feed_post_comment_parent_comment_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX ix_feed_post_comment_parent_comment_id ON public.feed_post_comment USING btree (parent_comment_id);


--
-- Name: ix_feed_post_comment_post_parent_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX ix_feed_post_comment_post_parent_id ON public.feed_post_comment USING btree (feed_post_id, parent_comment_id, id);


--
-- Name: ix_feed_post_comment_user_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX ix_feed_post_comment_user_id ON public.feed_post_comment USING btree (user_id);


--
-- Name: ix_media_news_comment_media_news_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX ix_media_news_comment_media_news_id ON public.media_news_comment USING btree (media_news_id);


--
-- Name: ix_media_news_comment_parent_comment_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX ix_media_news_comment_parent_comment_id ON public.media_news_comment USING btree (parent_comment_id);


--
-- Name: ix_media_news_comment_post_parent_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX ix_media_news_comment_post_parent_id ON public.media_news_comment USING btree (media_news_id, parent_comment_id, id);


--
-- Name: ix_media_news_comment_user_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX ix_media_news_comment_user_id ON public.media_news_comment USING btree (user_id);


--
-- Name: ix_feed_post_achievement_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX ix_feed_post_achievement_id ON public.feed_post USING btree (achievement_id);


--
-- Name: ix_feed_post_created_at_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX ix_feed_post_created_at_id ON public.feed_post USING btree (created_at DESC, id DESC);


--
-- Name: ix_feed_post_referenced_card_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX ix_feed_post_referenced_card_id ON public.feed_post USING btree (referenced_card_id);


--
-- Name: ix_feed_post_source_comment_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX ix_feed_post_source_comment_id ON public.feed_post USING btree (source_comment_id);


--
-- Name: ix_feed_post_user_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX ix_feed_post_user_id ON public.feed_post USING btree (user_id);


--
-- Name: ix_feed_post_user_id_created_at_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX ix_feed_post_user_id_created_at_id ON public.feed_post USING btree (user_id, created_at DESC, id DESC);


--
-- Name: ix_feed_post_watch_session_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX ix_feed_post_watch_session_id ON public.feed_post USING btree (watch_session_id);


--
-- Name: ix_film_actor_film_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX ix_film_actor_film_id ON public.film_actor USING btree (film_id);


--
-- Name: ix_film_actor_person_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX ix_film_actor_person_id ON public.film_actor USING btree (person_id);


--
-- Name: ix_film_award_badge_film_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX ix_film_award_badge_film_id ON public.film_award_badge USING btree (film_id);


--
-- Name: ix_film_franchise_key; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX ix_film_franchise_key ON public.film USING btree (franchise_key);


--
-- Name: ix_film_imdb_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX ix_film_imdb_id ON public.film USING btree (imdb_id);


--
-- Name: ix_film_kinopoisk_id; Type: INDEX; Schema: public; Owner: -
--

CREATE UNIQUE INDEX ix_film_kinopoisk_id ON public.film USING btree (kinopoisk_id);


--
-- Name: ix_film_primary_director_kinopoisk_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX ix_film_primary_director_kinopoisk_id ON public.film USING btree (primary_director_kinopoisk_id);


--
-- Name: ix_film_tmdb_id; Type: INDEX; Schema: public; Owner: -
--

CREATE UNIQUE INDEX ix_film_tmdb_id ON public.film USING btree (tmdb_id);


--
-- Name: ix_gate_access_request_telegram_user_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX ix_gate_access_request_telegram_user_id ON public.gate_access_request USING btree (telegram_user_id);


--
-- Name: ix_monthly_recap_nudge_state_user_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX ix_monthly_recap_nudge_state_user_id ON public.monthly_recap_nudge_state USING btree (user_id);


--
-- Name: ix_personal_digest_delivery_state_user_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX ix_personal_digest_delivery_state_user_id ON public.personal_digest_delivery_state USING btree (user_id);


--
-- Name: ix_reaction_type_category_slug; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX ix_reaction_type_category_slug ON public.reaction_type USING btree (category_slug);


--
-- Name: ix_subscribed_activity_digest_state_recipient_user_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX ix_subscribed_activity_digest_state_recipient_user_id ON public.subscribed_activity_digest_state USING btree (recipient_user_id);


--
-- Name: ix_taste_quiz_invite_owner_user_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX ix_taste_quiz_invite_owner_user_id ON public.taste_quiz_invite USING btree (owner_user_id);


--
-- Name: ix_taste_quiz_invite_token; Type: INDEX; Schema: public; Owner: -
--

CREATE UNIQUE INDEX ix_taste_quiz_invite_token ON public.taste_quiz_invite USING btree (token);


--
-- Name: ix_taste_quiz_pair_progress_guesser_user_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX ix_taste_quiz_pair_progress_guesser_user_id ON public.taste_quiz_pair_progress USING btree (guesser_user_id);


--
-- Name: ix_taste_quiz_pair_progress_owner_user_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX ix_taste_quiz_pair_progress_owner_user_id ON public.taste_quiz_pair_progress USING btree (owner_user_id);


--
-- Name: ix_taste_quiz_session_active_pair; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX ix_taste_quiz_session_active_pair ON public.taste_quiz_session USING btree (guesser_user_id, owner_user_id, status);


--
-- Name: ix_taste_quiz_session_card_card_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX ix_taste_quiz_session_card_card_id ON public.taste_quiz_session_card USING btree (card_id);


--
-- Name: ix_taste_quiz_session_card_session_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX ix_taste_quiz_session_card_session_id ON public.taste_quiz_session_card USING btree (session_id);


--
-- Name: ix_taste_quiz_session_guesser_user_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX ix_taste_quiz_session_guesser_user_id ON public.taste_quiz_session USING btree (guesser_user_id);


--
-- Name: ix_taste_quiz_session_owner_user_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX ix_taste_quiz_session_owner_user_id ON public.taste_quiz_session USING btree (owner_user_id);


--
-- Name: ix_taste_quiz_session_status; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX ix_taste_quiz_session_status ON public.taste_quiz_session USING btree (status);


--
-- Name: ix_user_achievement_pin_user_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX ix_user_achievement_pin_user_id ON public.user_achievement_pin USING btree (user_id);


--
-- Name: ix_user_achievement_user_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX ix_user_achievement_user_id ON public.user_achievement USING btree (user_id);


--
-- Name: ix_user_card_catalog_item_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX ix_user_card_catalog_item_id ON public.user_card USING btree (catalog_item_id);


--
-- Name: ix_user_card_category_user_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX ix_user_card_category_user_id ON public.user_card_category USING btree (user_id);


--
-- Name: ix_user_card_category_user_id_name; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX ix_user_card_category_user_id_name ON public.user_card_category USING btree (user_id, name);


--
-- Name: ix_user_card_created_at_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX ix_user_card_created_at_id ON public.user_card USING btree (created_at DESC, id DESC);


--
-- Name: ix_user_card_film_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX ix_user_card_film_id ON public.user_card USING btree (film_id);


--
-- Name: ix_user_card_provider; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX ix_user_card_provider ON public.user_card USING btree (provider);


--
-- Name: ix_user_card_updated_at_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX ix_user_card_updated_at_id ON public.user_card USING btree (updated_at DESC, id DESC);


--
-- Name: ix_user_card_user_card_category_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX ix_user_card_user_card_category_id ON public.user_card USING btree (user_card_category_id);


--
-- Name: ix_user_card_user_favorites_order; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX ix_user_card_user_favorites_order ON public.user_card USING btree (user_id, favorite_marked_at DESC NULLS LAST, id DESC) WHERE (is_favorite IS TRUE);


--
-- Name: ix_user_card_user_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX ix_user_card_user_id ON public.user_card USING btree (user_id);


--
-- Name: ix_user_card_user_id_created_at_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX ix_user_card_user_id_created_at_id ON public.user_card USING btree (user_id, created_at DESC, id DESC);


--
-- Name: ix_user_card_user_rated_films; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX ix_user_card_user_rated_films ON public.user_card USING btree (user_id, film_id) WHERE ((is_planned IS FALSE) AND (rating >= (1)::double precision) AND (film_id IS NOT NULL));


--
-- Name: ix_user_collection_pin_user_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX ix_user_collection_pin_user_id ON public.user_collection_pin USING btree (user_id);


--
-- Name: ix_user_collection_pin_user_id_sort_order; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX ix_user_collection_pin_user_id_sort_order ON public.user_collection_pin USING btree (user_id, sort_order);


--
-- Name: ix_user_collection_progress_user_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX ix_user_collection_progress_user_id ON public.user_collection_progress USING btree (user_id);


--
-- Name: ix_user_profile_slug; Type: INDEX; Schema: public; Owner: -
--

CREATE UNIQUE INDEX ix_user_profile_slug ON public."user" USING btree (profile_slug);


--
-- Name: ix_user_reaction_reaction_type_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX ix_user_reaction_reaction_type_id ON public.user_reaction USING btree (reaction_type_id);


--
-- Name: ix_user_reaction_target_kind_type_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX ix_user_reaction_target_kind_type_id ON public.user_reaction USING btree (target_kind, target_id, reaction_type_id, id DESC);


--
-- Name: ix_user_reaction_user_target_kind; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX ix_user_reaction_user_target_kind ON public.user_reaction USING btree (user_id, target_kind, target_id);


--
-- Name: ix_user_subscription_follower_user_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX ix_user_subscription_follower_user_id ON public.user_subscription USING btree (follower_user_id);


--
-- Name: ix_user_subscription_following_user_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX ix_user_subscription_following_user_id ON public.user_subscription USING btree (following_user_id);


--
-- Name: ix_user_telegram_user_id; Type: INDEX; Schema: public; Owner: -
--

CREATE UNIQUE INDEX ix_user_telegram_user_id ON public."user" USING btree (telegram_user_id);


--
-- Name: ix_watch_party_film_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX ix_watch_party_film_id ON public.watch_party USING btree (film_id);


--
-- Name: ix_watch_party_host_user_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX ix_watch_party_host_user_id ON public.watch_party USING btree (host_user_id);


--
-- Name: ix_watch_party_invite_slug; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX ix_watch_party_invite_slug ON public.watch_party USING btree (invite_slug);


--
-- Name: ix_watch_party_member_party_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX ix_watch_party_member_party_id ON public.watch_party_member USING btree (party_id);


--
-- Name: ix_watch_party_member_party_status; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX ix_watch_party_member_party_status ON public.watch_party_member USING btree (party_id, status);


--
-- Name: ix_watch_party_member_status; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX ix_watch_party_member_status ON public.watch_party_member USING btree (status);


--
-- Name: ix_watch_party_member_user_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX ix_watch_party_member_user_id ON public.watch_party_member USING btree (user_id);


--
-- Name: ix_watch_party_member_user_status; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX ix_watch_party_member_user_status ON public.watch_party_member USING btree (user_id, status);


--
-- Name: ix_watch_party_status; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX ix_watch_party_status ON public.watch_party USING btree (status);


--
-- Name: ix_watch_party_watch_session_link_party_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX ix_watch_party_watch_session_link_party_id ON public.watch_party_watch_session_link USING btree (watch_party_id);


--
-- Name: ix_watch_session_anchor_catalog_item_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX ix_watch_session_anchor_catalog_item_id ON public.watch_session USING btree (anchor_catalog_item_id);


--
-- Name: ix_watch_session_anchor_film_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX ix_watch_session_anchor_film_id ON public.watch_session USING btree (anchor_film_id);


--
-- Name: ix_watch_session_feed_post_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX ix_watch_session_feed_post_id ON public.watch_session USING btree (feed_post_id);


--
-- Name: ix_watch_session_initiator_user_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX ix_watch_session_initiator_user_id ON public.watch_session USING btree (initiator_user_id);


--
-- Name: ix_watch_session_source_watchlist_entry_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX ix_watch_session_source_watchlist_entry_id ON public.watch_session USING btree (source_watchlist_entry_id);


--
-- Name: ix_watch_session_status; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX ix_watch_session_status ON public.watch_session USING btree (status);


--
-- Name: ix_watch_session_status_first_rated_at; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX ix_watch_session_status_first_rated_at ON public.watch_session USING btree (status, first_rated_at);


--
-- Name: ix_watchlist_entry_card_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX ix_watchlist_entry_card_id ON public.watchlist_entry USING btree (card_id);


--
-- Name: ix_watchlist_entry_user_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX ix_watchlist_entry_user_id ON public.watchlist_entry USING btree (user_id);


--
-- Name: ix_watchlist_entry_user_id_created_at_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX ix_watchlist_entry_user_id_created_at_id ON public.watchlist_entry USING btree (user_id, created_at DESC, id DESC);


--
-- Name: ix_weekly_controversy_state_user_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX ix_weekly_controversy_state_user_id ON public.weekly_controversy_state USING btree (user_id);


--
-- Name: ix_weekly_controversy_state_week_start; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX ix_weekly_controversy_state_week_start ON public.weekly_controversy_state USING btree (week_start);


--
-- Name: ix_year_recap_snapshot_user_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX ix_year_recap_snapshot_user_id ON public.year_recap_snapshot USING btree (user_id);


--
-- Name: uq_user_card_user_catalog_item_id_partial; Type: INDEX; Schema: public; Owner: -
--

CREATE UNIQUE INDEX uq_user_card_user_catalog_item_id_partial ON public.user_card USING btree (user_id, catalog_item_id) WHERE (catalog_item_id IS NOT NULL);


--
-- Name: uq_user_card_user_film_id_partial; Type: INDEX; Schema: public; Owner: -
--

CREATE UNIQUE INDEX uq_user_card_user_film_id_partial ON public.user_card USING btree (user_id, film_id) WHERE (film_id IS NOT NULL);


--
-- Name: uq_user_card_user_provider_external_kinopoisk_partial; Type: INDEX; Schema: public; Owner: -
--

CREATE UNIQUE INDEX uq_user_card_user_provider_external_kinopoisk_partial ON public.user_card USING btree (user_id, provider, external_id) WHERE (((provider)::text = 'kinopoisk'::text) AND (external_id IS NOT NULL));


--
-- Name: uq_user_card_user_provider_external_youtube_partial; Type: INDEX; Schema: public; Owner: -
--

CREATE UNIQUE INDEX uq_user_card_user_provider_external_youtube_partial ON public.user_card USING btree (user_id, provider, external_id) WHERE (((provider)::text = 'youtube'::text) AND (external_id IS NOT NULL));


--
-- Name: uq_watchlist_entry_user_card; Type: INDEX; Schema: public; Owner: -
--

CREATE UNIQUE INDEX uq_watchlist_entry_user_card ON public.watchlist_entry USING btree (user_id, card_id);


--
-- Name: catalog_item catalog_item_film_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.catalog_item
    ADD CONSTRAINT catalog_item_film_id_fkey FOREIGN KEY (film_id) REFERENCES public.film(id) ON DELETE CASCADE;


--
-- Name: feed_post_comment feed_post_comment_feed_post_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.feed_post_comment
    ADD CONSTRAINT feed_post_comment_feed_post_id_fkey FOREIGN KEY (feed_post_id) REFERENCES public.feed_post(id) ON DELETE CASCADE;


--
-- Name: feed_post_comment feed_post_comment_parent_comment_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.feed_post_comment
    ADD CONSTRAINT feed_post_comment_parent_comment_id_fkey FOREIGN KEY (parent_comment_id) REFERENCES public.feed_post_comment(id) ON DELETE CASCADE;


--
-- Name: feed_post_comment feed_post_comment_user_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.feed_post_comment
    ADD CONSTRAINT feed_post_comment_user_id_fkey FOREIGN KEY (user_id) REFERENCES public."user"(id) ON DELETE CASCADE;


--
-- Name: media_news_comment media_news_comment_parent_comment_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.media_news_comment
    ADD CONSTRAINT media_news_comment_parent_comment_id_fkey FOREIGN KEY (parent_comment_id) REFERENCES public.media_news_comment(id) ON DELETE CASCADE;


--
-- Name: media_news_comment media_news_comment_user_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.media_news_comment
    ADD CONSTRAINT media_news_comment_user_id_fkey FOREIGN KEY (user_id) REFERENCES public."user"(id) ON DELETE CASCADE;


--
-- Name: feed_post feed_post_referenced_movie_card_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.feed_post
    ADD CONSTRAINT feed_post_referenced_movie_card_id_fkey FOREIGN KEY (referenced_card_id) REFERENCES public.user_card(id) ON DELETE SET NULL;


--
-- Name: feed_post feed_post_source_comment_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.feed_post
    ADD CONSTRAINT feed_post_source_comment_id_fkey FOREIGN KEY (source_comment_id) REFERENCES public.card_comment(id) ON DELETE SET NULL;


--
-- Name: feed_post feed_post_user_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.feed_post
    ADD CONSTRAINT feed_post_user_id_fkey FOREIGN KEY (user_id) REFERENCES public."user"(id) ON DELETE CASCADE;


--
-- Name: film_actor film_actor_film_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.film_actor
    ADD CONSTRAINT film_actor_film_id_fkey FOREIGN KEY (film_id) REFERENCES public.film(id) ON DELETE CASCADE;


--
-- Name: film_actor film_actor_person_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.film_actor
    ADD CONSTRAINT film_actor_person_id_fkey FOREIGN KEY (person_id) REFERENCES public.person(id) ON DELETE CASCADE;


--
-- Name: film_award_badge film_award_badge_film_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.film_award_badge
    ADD CONSTRAINT film_award_badge_film_id_fkey FOREIGN KEY (film_id) REFERENCES public.film(id) ON DELETE CASCADE;


--
-- Name: catalog_item fk_catalog_item_game_id_game; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.catalog_item
    ADD CONSTRAINT fk_catalog_item_game_id_game FOREIGN KEY (game_id) REFERENCES public.game(id) ON DELETE CASCADE;


--
-- Name: collection_film fk_collection_film_collection_id_collection; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.collection_film
    ADD CONSTRAINT fk_collection_film_collection_id_collection FOREIGN KEY (collection_id) REFERENCES public.collection(id) ON DELETE CASCADE;


--
-- Name: collection_film fk_collection_film_film_id_film; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.collection_film
    ADD CONSTRAINT fk_collection_film_film_id_film FOREIGN KEY (film_id) REFERENCES public.film(id) ON DELETE CASCADE;


--
-- Name: feed_post fk_feed_post_watch_session_id; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.feed_post
    ADD CONSTRAINT fk_feed_post_watch_session_id FOREIGN KEY (watch_session_id) REFERENCES public.watch_session(id) ON DELETE SET NULL;


--
-- Name: feed_post fk_feed_post_achievement_id; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.feed_post
    ADD CONSTRAINT fk_feed_post_achievement_id FOREIGN KEY (achievement_id) REFERENCES public.achievement(id) ON DELETE SET NULL;


--
-- Name: user_card fk_user_card_catalog_item_id_catalog_item; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.user_card
    ADD CONSTRAINT fk_user_card_catalog_item_id_catalog_item FOREIGN KEY (catalog_item_id) REFERENCES public.catalog_item(id) ON DELETE RESTRICT;


--
-- Name: user_card fk_user_card_user_card_category_id; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.user_card
    ADD CONSTRAINT fk_user_card_user_card_category_id FOREIGN KEY (user_card_category_id) REFERENCES public.user_card_category(id) ON DELETE RESTRICT;


--
-- Name: user_collection_pin fk_user_collection_pin_collection_id_collection; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.user_collection_pin
    ADD CONSTRAINT fk_user_collection_pin_collection_id_collection FOREIGN KEY (collection_id) REFERENCES public.collection(id) ON DELETE CASCADE;


--
-- Name: user_collection_pin fk_user_collection_pin_user_id_user; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.user_collection_pin
    ADD CONSTRAINT fk_user_collection_pin_user_id_user FOREIGN KEY (user_id) REFERENCES public."user"(id) ON DELETE CASCADE;


--
-- Name: user_collection_progress fk_user_collection_progress_collection_id_collection; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.user_collection_progress
    ADD CONSTRAINT fk_user_collection_progress_collection_id_collection FOREIGN KEY (collection_id) REFERENCES public.collection(id) ON DELETE CASCADE;


--
-- Name: user_collection_progress fk_user_collection_progress_user_id_user; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.user_collection_progress
    ADD CONSTRAINT fk_user_collection_progress_user_id_user FOREIGN KEY (user_id) REFERENCES public."user"(id) ON DELETE CASCADE;


--
-- Name: watchlist_entry fk_watchlist_entry_user_id_user; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.watchlist_entry
    ADD CONSTRAINT fk_watchlist_entry_user_id_user FOREIGN KEY (user_id) REFERENCES public."user"(id) ON DELETE CASCADE;


--
-- Name: watchlist_entry fk_watchlist_entry_watch_with_user_id_user; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.watchlist_entry
    ADD CONSTRAINT fk_watchlist_entry_watch_with_user_id_user FOREIGN KEY (watch_with_user_id) REFERENCES public."user"(id) ON DELETE SET NULL;


--
-- Name: weekly_controversy_state fk_weekly_controversy_state_link_card_id_user_card; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.weekly_controversy_state
    ADD CONSTRAINT fk_weekly_controversy_state_link_card_id_user_card FOREIGN KEY (link_card_id) REFERENCES public.user_card(id) ON DELETE SET NULL;


--
-- Name: monthly_recap_nudge_state monthly_recap_nudge_state_user_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.monthly_recap_nudge_state
    ADD CONSTRAINT monthly_recap_nudge_state_user_id_fkey FOREIGN KEY (user_id) REFERENCES public."user"(id) ON DELETE CASCADE;


--
-- Name: card_comment movie_card_comment_movie_card_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.card_comment
    ADD CONSTRAINT movie_card_comment_movie_card_id_fkey FOREIGN KEY (card_id) REFERENCES public.user_card(id) ON DELETE CASCADE;


--
-- Name: card_comment movie_card_comment_parent_comment_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.card_comment
    ADD CONSTRAINT movie_card_comment_parent_comment_id_fkey FOREIGN KEY (parent_comment_id) REFERENCES public.card_comment(id) ON DELETE CASCADE;


--
-- Name: card_comment movie_card_comment_user_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.card_comment
    ADD CONSTRAINT movie_card_comment_user_id_fkey FOREIGN KEY (user_id) REFERENCES public."user"(id) ON DELETE CASCADE;


--
-- Name: user_card movie_card_film_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.user_card
    ADD CONSTRAINT movie_card_film_id_fkey FOREIGN KEY (film_id) REFERENCES public.film(id) ON DELETE CASCADE;


--
-- Name: card_tag movie_card_tag_movie_card_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.card_tag
    ADD CONSTRAINT movie_card_tag_movie_card_id_fkey FOREIGN KEY (card_id) REFERENCES public.user_card(id) ON DELETE CASCADE;


--
-- Name: user_card movie_card_user_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.user_card
    ADD CONSTRAINT movie_card_user_id_fkey FOREIGN KEY (user_id) REFERENCES public."user"(id) ON DELETE CASCADE;


--
-- Name: personal_digest_delivery_state personal_digest_delivery_state_user_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.personal_digest_delivery_state
    ADD CONSTRAINT personal_digest_delivery_state_user_id_fkey FOREIGN KEY (user_id) REFERENCES public."user"(id) ON DELETE CASCADE;


--
-- Name: subscribed_activity_digest_state subscribed_activity_digest_state_recipient_user_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.subscribed_activity_digest_state
    ADD CONSTRAINT subscribed_activity_digest_state_recipient_user_id_fkey FOREIGN KEY (recipient_user_id) REFERENCES public."user"(id) ON DELETE CASCADE;


--
-- Name: taste_quiz_invite taste_quiz_invite_owner_user_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.taste_quiz_invite
    ADD CONSTRAINT taste_quiz_invite_owner_user_id_fkey FOREIGN KEY (owner_user_id) REFERENCES public."user"(id) ON DELETE CASCADE;


--
-- Name: taste_quiz_pair_progress taste_quiz_pair_progress_guesser_user_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.taste_quiz_pair_progress
    ADD CONSTRAINT taste_quiz_pair_progress_guesser_user_id_fkey FOREIGN KEY (guesser_user_id) REFERENCES public."user"(id) ON DELETE CASCADE;


--
-- Name: taste_quiz_pair_progress taste_quiz_pair_progress_owner_user_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.taste_quiz_pair_progress
    ADD CONSTRAINT taste_quiz_pair_progress_owner_user_id_fkey FOREIGN KEY (owner_user_id) REFERENCES public."user"(id) ON DELETE CASCADE;


--
-- Name: taste_quiz_session_card taste_quiz_session_card_card_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.taste_quiz_session_card
    ADD CONSTRAINT taste_quiz_session_card_card_id_fkey FOREIGN KEY (card_id) REFERENCES public.user_card(id) ON DELETE CASCADE;


--
-- Name: taste_quiz_session_card taste_quiz_session_card_session_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.taste_quiz_session_card
    ADD CONSTRAINT taste_quiz_session_card_session_id_fkey FOREIGN KEY (session_id) REFERENCES public.taste_quiz_session(id) ON DELETE CASCADE;


--
-- Name: taste_quiz_session taste_quiz_session_guesser_user_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.taste_quiz_session
    ADD CONSTRAINT taste_quiz_session_guesser_user_id_fkey FOREIGN KEY (guesser_user_id) REFERENCES public."user"(id) ON DELETE CASCADE;


--
-- Name: taste_quiz_session taste_quiz_session_owner_user_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.taste_quiz_session
    ADD CONSTRAINT taste_quiz_session_owner_user_id_fkey FOREIGN KEY (owner_user_id) REFERENCES public."user"(id) ON DELETE CASCADE;


--
-- Name: user_achievement user_achievement_achievement_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.user_achievement
    ADD CONSTRAINT user_achievement_achievement_id_fkey FOREIGN KEY (achievement_id) REFERENCES public.achievement(id) ON DELETE CASCADE;


--
-- Name: user_achievement_pin user_achievement_pin_achievement_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.user_achievement_pin
    ADD CONSTRAINT user_achievement_pin_achievement_id_fkey FOREIGN KEY (achievement_id) REFERENCES public.achievement(id) ON DELETE CASCADE;


--
-- Name: user_achievement_pin user_achievement_pin_user_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.user_achievement_pin
    ADD CONSTRAINT user_achievement_pin_user_id_fkey FOREIGN KEY (user_id) REFERENCES public."user"(id) ON DELETE CASCADE;


--
-- Name: user_achievement user_achievement_user_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.user_achievement
    ADD CONSTRAINT user_achievement_user_id_fkey FOREIGN KEY (user_id) REFERENCES public."user"(id) ON DELETE CASCADE;


--
-- Name: user_card_category user_card_category_user_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.user_card_category
    ADD CONSTRAINT user_card_category_user_id_fkey FOREIGN KEY (user_id) REFERENCES public."user"(id) ON DELETE CASCADE;


--
-- Name: user_reaction user_reaction_reaction_type_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.user_reaction
    ADD CONSTRAINT user_reaction_reaction_type_id_fkey FOREIGN KEY (reaction_type_id) REFERENCES public.reaction_type(id) ON DELETE RESTRICT;


--
-- Name: user_reaction user_reaction_user_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.user_reaction
    ADD CONSTRAINT user_reaction_user_id_fkey FOREIGN KEY (user_id) REFERENCES public."user"(id) ON DELETE CASCADE;


--
-- Name: user_subscription user_subscription_follower_user_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.user_subscription
    ADD CONSTRAINT user_subscription_follower_user_id_fkey FOREIGN KEY (follower_user_id) REFERENCES public."user"(id) ON DELETE CASCADE;


--
-- Name: user_subscription user_subscription_following_user_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.user_subscription
    ADD CONSTRAINT user_subscription_following_user_id_fkey FOREIGN KEY (following_user_id) REFERENCES public."user"(id) ON DELETE CASCADE;


--
-- Name: watch_party watch_party_film_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.watch_party
    ADD CONSTRAINT watch_party_film_id_fkey FOREIGN KEY (film_id) REFERENCES public.film(id) ON DELETE CASCADE;


--
-- Name: watch_party watch_party_host_user_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.watch_party
    ADD CONSTRAINT watch_party_host_user_id_fkey FOREIGN KEY (host_user_id) REFERENCES public."user"(id) ON DELETE CASCADE;


--
-- Name: watch_party_member watch_party_member_party_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.watch_party_member
    ADD CONSTRAINT watch_party_member_party_id_fkey FOREIGN KEY (party_id) REFERENCES public.watch_party(id) ON DELETE CASCADE;


--
-- Name: watch_party_member watch_party_member_user_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.watch_party_member
    ADD CONSTRAINT watch_party_member_user_id_fkey FOREIGN KEY (user_id) REFERENCES public."user"(id) ON DELETE CASCADE;


--
-- Name: watch_party_watch_session_link watch_party_watch_session_link_watch_party_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.watch_party_watch_session_link
    ADD CONSTRAINT watch_party_watch_session_link_watch_party_id_fkey FOREIGN KEY (watch_party_id) REFERENCES public.watch_party(id) ON DELETE CASCADE;


--
-- Name: watch_party_watch_session_link watch_party_watch_session_link_watch_session_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.watch_party_watch_session_link
    ADD CONSTRAINT watch_party_watch_session_link_watch_session_id_fkey FOREIGN KEY (watch_session_id) REFERENCES public.watch_session(id) ON DELETE CASCADE;


--
-- Name: watch_session watch_session_anchor_catalog_item_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.watch_session
    ADD CONSTRAINT watch_session_anchor_catalog_item_id_fkey FOREIGN KEY (anchor_catalog_item_id) REFERENCES public.catalog_item(id) ON DELETE CASCADE;


--
-- Name: watch_session watch_session_anchor_film_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.watch_session
    ADD CONSTRAINT watch_session_anchor_film_id_fkey FOREIGN KEY (anchor_film_id) REFERENCES public.film(id) ON DELETE CASCADE;


--
-- Name: watch_session watch_session_feed_post_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.watch_session
    ADD CONSTRAINT watch_session_feed_post_id_fkey FOREIGN KEY (feed_post_id) REFERENCES public.feed_post(id) ON DELETE SET NULL;


--
-- Name: watch_session watch_session_initiator_user_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.watch_session
    ADD CONSTRAINT watch_session_initiator_user_id_fkey FOREIGN KEY (initiator_user_id) REFERENCES public."user"(id) ON DELETE CASCADE;


--
-- Name: watch_session watch_session_source_watchlist_entry_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.watch_session
    ADD CONSTRAINT watch_session_source_watchlist_entry_id_fkey FOREIGN KEY (source_watchlist_entry_id) REFERENCES public.watchlist_entry(id) ON DELETE SET NULL;


--
-- Name: weekly_controversy_state weekly_controversy_state_anchor_catalog_item_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.weekly_controversy_state
    ADD CONSTRAINT weekly_controversy_state_anchor_catalog_item_id_fkey FOREIGN KEY (anchor_catalog_item_id) REFERENCES public.catalog_item(id) ON DELETE SET NULL;


--
-- Name: weekly_controversy_state weekly_controversy_state_anchor_film_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.weekly_controversy_state
    ADD CONSTRAINT weekly_controversy_state_anchor_film_id_fkey FOREIGN KEY (anchor_film_id) REFERENCES public.film(id) ON DELETE SET NULL;


--
-- Name: weekly_controversy_state weekly_controversy_state_user_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.weekly_controversy_state
    ADD CONSTRAINT weekly_controversy_state_user_id_fkey FOREIGN KEY (user_id) REFERENCES public."user"(id) ON DELETE CASCADE;


--
-- Name: year_recap_snapshot year_recap_snapshot_user_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.year_recap_snapshot
    ADD CONSTRAINT year_recap_snapshot_user_id_fkey FOREIGN KEY (user_id) REFERENCES public."user"(id) ON DELETE CASCADE;


--
-- Name: media_rss_source; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE IF NOT EXISTS public.media_rss_source (
    id integer NOT NULL,
    slug character varying(32) NOT NULL,
    feed_url character varying(2048) NOT NULL,
    enabled boolean DEFAULT true NOT NULL,
    etag text,
    last_modified text,
    last_polled_at timestamp with time zone,
    last_success_at timestamp with time zone,
    last_error text,
    backoff_until timestamp with time zone
);


--
-- Name: media_rss_source_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

CREATE SEQUENCE IF NOT EXISTS public.media_rss_source_id_seq
    AS integer
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: media_rss_source_id_seq; Type: SEQUENCE OWNED BY; Schema: public; Owner: -
--

ALTER SEQUENCE public.media_rss_source_id_seq OWNED BY public.media_rss_source.id;


--
-- Name: media_news_item; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE IF NOT EXISTS public.media_news_item (
    id integer NOT NULL,
    source_id integer NOT NULL,
    guid character varying(2048) NOT NULL,
    title text NOT NULL,
    summary text DEFAULT ''::text NOT NULL,
    link character varying(2048) NOT NULL,
    image_url character varying(2048),
    published_at timestamp with time zone NOT NULL,
    fetched_at timestamp with time zone DEFAULT now() NOT NULL
);


--
-- Name: media_news_item_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

CREATE SEQUENCE IF NOT EXISTS public.media_news_item_id_seq
    AS integer
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: media_news_item_id_seq; Type: SEQUENCE OWNED BY; Schema: public; Owner: -
--

ALTER SEQUENCE public.media_news_item_id_seq OWNED BY public.media_news_item.id;


--
-- Name: media_news_cluster; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE IF NOT EXISTS public.media_news_cluster (
    id integer NOT NULL,
    sort_at timestamp with time zone NOT NULL,
    canonical_title text NOT NULL,
    canonical_link character varying(2048) NOT NULL,
    primary_image_url character varying(2048),
    primary_source_id integer NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL
);


--
-- Name: media_news_cluster_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

CREATE SEQUENCE IF NOT EXISTS public.media_news_cluster_id_seq
    AS integer
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: media_news_cluster_id_seq; Type: SEQUENCE OWNED BY; Schema: public; Owner: -
--

ALTER SEQUENCE public.media_news_cluster_id_seq OWNED BY public.media_news_cluster.id;


--
-- Name: media_news_cluster_member; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE IF NOT EXISTS public.media_news_cluster_member (
    cluster_id integer NOT NULL,
    item_id integer NOT NULL
);


--
-- Name: media_rss_source id; Type: DEFAULT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.media_rss_source ALTER COLUMN id SET DEFAULT nextval('public.media_rss_source_id_seq'::regclass);


--
-- Name: media_news_item id; Type: DEFAULT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.media_news_item ALTER COLUMN id SET DEFAULT nextval('public.media_news_item_id_seq'::regclass);


--
-- Name: media_news_cluster id; Type: DEFAULT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.media_news_cluster ALTER COLUMN id SET DEFAULT nextval('public.media_news_cluster_id_seq'::regclass);


--
-- Name: media_rss_source media_rss_source_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.media_rss_source
    ADD CONSTRAINT media_rss_source_pkey PRIMARY KEY (id);


--
-- Name: media_news_item media_news_item_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.media_news_item
    ADD CONSTRAINT media_news_item_pkey PRIMARY KEY (id);


--
-- Name: media_news_cluster media_news_cluster_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.media_news_cluster
    ADD CONSTRAINT media_news_cluster_pkey PRIMARY KEY (id);


--
-- Name: media_news_cluster_member media_news_cluster_member_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.media_news_cluster_member
    ADD CONSTRAINT media_news_cluster_member_pkey PRIMARY KEY (cluster_id, item_id);


--
-- Name: media_rss_source media_rss_source_slug_key; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.media_rss_source
    ADD CONSTRAINT media_rss_source_slug_key UNIQUE (slug);


--
-- Name: media_news_item media_news_item_source_id_guid_key; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.media_news_item
    ADD CONSTRAINT media_news_item_source_id_guid_key UNIQUE (source_id, guid);


--
-- Name: media_news_cluster_member media_news_cluster_member_item_id_key; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.media_news_cluster_member
    ADD CONSTRAINT media_news_cluster_member_item_id_key UNIQUE (item_id);


--
-- Name: ix_media_news_item_published_at; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX IF NOT EXISTS ix_media_news_item_published_at ON public.media_news_item USING btree (published_at);


--
-- Name: ix_media_news_cluster_sort_at_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX IF NOT EXISTS ix_media_news_cluster_sort_at_id ON public.media_news_cluster USING btree (sort_at DESC, id DESC);


--
-- Name: media_news_item media_news_item_source_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.media_news_item
    ADD CONSTRAINT media_news_item_source_id_fkey FOREIGN KEY (source_id) REFERENCES public.media_rss_source(id) ON DELETE CASCADE;


--
-- Name: media_news_cluster media_news_cluster_primary_source_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.media_news_cluster
    ADD CONSTRAINT media_news_cluster_primary_source_id_fkey FOREIGN KEY (primary_source_id) REFERENCES public.media_rss_source(id);


--
-- Name: media_news_cluster_member media_news_cluster_member_cluster_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.media_news_cluster_member
    ADD CONSTRAINT media_news_cluster_member_cluster_id_fkey FOREIGN KEY (cluster_id) REFERENCES public.media_news_cluster(id) ON DELETE CASCADE;


--
-- Name: media_news_cluster_member media_news_cluster_member_item_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.media_news_cluster_member
    ADD CONSTRAINT media_news_cluster_member_item_id_fkey FOREIGN KEY (item_id) REFERENCES public.media_news_item(id) ON DELETE CASCADE;


--
-- Name: media_news_comment media_news_comment_media_news_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.media_news_comment
    ADD CONSTRAINT media_news_comment_media_news_id_fkey FOREIGN KEY (media_news_id) REFERENCES public.media_news_cluster(id) ON DELETE CASCADE;


--
-- Data for Name: media_rss_source; Type: TABLE DATA; Schema: public; Owner: -
--

INSERT INTO public.media_rss_source (slug, feed_url)
VALUES
    ('kinopoisk', 'https://www.kinopoisk.ru/news.rss'),
    ('film_ru', 'https://www.film.ru/rss.xml'),
    ('kg_portal', 'https://kg-portal.ru/rss/news_all.rss')
ON CONFLICT (slug) DO NOTHING;


--
-- PostgreSQL database dump complete
--

\unrestrict Gyr2PS2syTBttNfqHYhITIbz0bfzQwvt78AOW7AjqrBOnabCtnEfhiKs6XWbdeq
