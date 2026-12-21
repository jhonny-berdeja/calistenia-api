CREATE TABLE calistenia.exercises (
    id         BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    name       TEXT        NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE calistenia.routines (
    id         BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    name       TEXT        NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE calistenia.routines_exercises (
    id_exercise BIGINT      NOT NULL REFERENCES calistenia.exercises (id) ON DELETE CASCADE,
    id_routine  BIGINT      NOT NULL REFERENCES calistenia.routines (id) ON DELETE CASCADE,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    PRIMARY KEY (id_routine, id_exercise)
);

CREATE INDEX idx_routines_exercises_id_exercise ON calistenia.routines_exercises (id_exercise);

CREATE TABLE calistenia.users_routines (
    id_user    BIGINT      NOT NULL REFERENCES auth.users (id) ON DELETE CASCADE,
    id_routine BIGINT      NOT NULL REFERENCES calistenia.routines (id) ON DELETE CASCADE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    PRIMARY KEY (id_user, id_routine)
);

CREATE INDEX idx_users_routines_id_routine ON calistenia.users_routines (id_routine);

CREATE TABLE calistenia.groups (
    id         BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    name       TEXT        NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE calistenia.groups_users (
    id_group   BIGINT      NOT NULL REFERENCES calistenia.groups (id) ON DELETE CASCADE,
    id_user    BIGINT      NOT NULL REFERENCES auth.users (id) ON DELETE CASCADE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    PRIMARY KEY (id_group, id_user)
);

CREATE INDEX idx_groups_users_id_user ON calistenia.groups_users (id_user);
