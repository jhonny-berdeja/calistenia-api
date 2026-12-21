CREATE TABLE auth.users (
    id         BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    name       TEXT        NOT NULL,
    last_name  TEXT        NOT NULL,
    email      TEXT        NOT NULL UNIQUE,
    phone      TEXT,
    password   TEXT        NOT NULL, -- stores a hash, never plain text
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE auth.roles (
    id         BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    name       TEXT        NOT NULL UNIQUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE auth.users_roles (
    id_user    BIGINT      NOT NULL REFERENCES auth.users (id) ON DELETE CASCADE,
    id_role    BIGINT      NOT NULL REFERENCES auth.roles (id) ON DELETE CASCADE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    PRIMARY KEY (id_user, id_role)
);

CREATE INDEX idx_users_roles_id_role ON auth.users_roles (id_role);
