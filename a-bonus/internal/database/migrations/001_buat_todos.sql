-- Aturan penting juga dijaga database: lapisan pertahanan terakhir.
CREATE TABLE bonus_todos (
    id          BIGINT      GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    judul       TEXT        NOT NULL CHECK (char_length(judul) BETWEEN 1 AND 100),
    selesai     BOOLEAN     NOT NULL DEFAULT false,
    dibuat_pada TIMESTAMPTZ NOT NULL DEFAULT now(),
    diubah_pada TIMESTAMPTZ NOT NULL DEFAULT now()
);
