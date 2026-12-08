CREATE TABLE users (
    id            UUID         PRIMARY KEY DEFAULT gen_random_uuid(),
    name          VARCHAR(100) NOT NULL,
    email         VARCHAR(255) NOT NULL,
    password_hash VARCHAR(255) NOT NULL,
    created_at    TIMESTAMPTZ  NOT NULL DEFAULT now(),
    updated_at    TIMESTAMPTZ  NOT NULL DEFAULT now(),

    CONSTRAINT users_name_not_blank CHECK (btrim(name) <> '')
);

-- E-mail único sem diferenciar maiúsculas/minúsculas (Ana@x.com = ana@x.com).
CREATE UNIQUE INDEX users_email_unique_idx ON users (lower(email));
