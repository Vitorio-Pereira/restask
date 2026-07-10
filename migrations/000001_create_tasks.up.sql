CREATE TYPE task_status AS ENUM ('pending', 'in_progress', 'done');

CREATE TABLE
    tasks (
        id UUID PRIMARY KEY,
        title TEXT NOT NULL,
        status task_status NOT NULL,
        created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
        updated_at TIMESTAMPTZ NOT NULL
    )