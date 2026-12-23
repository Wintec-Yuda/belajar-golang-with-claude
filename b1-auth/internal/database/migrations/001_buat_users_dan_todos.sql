CREATE TABLE b1_users (
    id            BIGINT      GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    email         TEXT        NOT NULL UNIQUE,
    password_hash TEXT        NOT NULL,  -- hash bcrypt, BUKAN password
    dibuat_pada   TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE b1_todos (
    id          BIGINT      GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    user_id     BIGINT      NOT NULL REFERENCES b1_users (id) ON DELETE CASCADE,
    judul       TEXT        NOT NULL CHECK (char_length(judul) BETWEEN 1 AND 100),
    selesai     BOOLEAN     NOT NULL DEFAULT false,
    dibuat_pada TIMESTAMPTZ NOT NULL DEFAULT now(),
    diubah_pada TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX b1_todos_user_id ON b1_todos (user_id, id);
