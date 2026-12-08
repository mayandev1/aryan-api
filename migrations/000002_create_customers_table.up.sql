CREATE TABLE customers (
    id         UUID         PRIMARY KEY DEFAULT gen_random_uuid(),
    name       VARCHAR(100) NOT NULL,
    email      VARCHAR(255) NOT NULL,
    phone      VARCHAR(20),
    created_at TIMESTAMPTZ  NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ  NOT NULL DEFAULT now(),

    CONSTRAINT customers_name_not_blank CHECK (btrim(name) <> '')
);

-- E-mail único sem diferenciar maiúsculas/minúsculas (Ana@x.com = ana@x.com).
CREATE UNIQUE INDEX customers_email_unique_idx ON customers (lower(email));
