-- +goose Up
-- +goose StatementBegin
CREATE TABLE IF NOT EXISTS public.crop_data
(
    "N" bigint NOT NULL,
    "P" bigint NOT NULL,
    "K" bigint NOT NULL,
    temperature real NOT NULL,
    humidity real NOT NULL,
    ph real NOT NULL,
    rainfall real NOT NULL,
    label character varying COLLATE pg_catalog."default" NOT NULL
)

TABLESPACE pg_default;

ALTER TABLE IF EXISTS public.crop_data
    OWNER to postgres;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS public.crop_data;
-- +goose StatementEnd 