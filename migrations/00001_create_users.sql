-- +goose Up
CREATE TABLE users
(
    id int GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    email text NOT NULL,
    password_hash text NOT NULL,
    created timestamptz NOT NULL DEFAULT NOW(),

    CONSTRAINT users_email_unique UNIQUE (email)
);

-- +goose Down
DROP TABLE IF EXISTS users;
