-- +goose Up
ALTER TABLE public.film ADD COLUMN IF NOT EXISTS palette_dominant character varying(7);
ALTER TABLE public.film ADD COLUMN IF NOT EXISTS palette_accent character varying(7);
ALTER TABLE public.film ADD COLUMN IF NOT EXISTS palette_muted character varying(7);

-- +goose Down
ALTER TABLE public.film DROP COLUMN IF EXISTS palette_dominant;
ALTER TABLE public.film DROP COLUMN IF EXISTS palette_accent;
ALTER TABLE public.film DROP COLUMN IF EXISTS palette_muted;
