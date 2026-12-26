-- +goose Up
ALTER TABLE "user" DROP COLUMN IF EXISTS bio;

-- +goose Down
ALTER TABLE "user" ADD COLUMN bio character varying(500);
