CREATE TABLE tasks (
    task_id          uuid        PRIMARY KEY DEFAULT gen_random_uuid(),
    title            text        NOT NULL CHECK (length(btrim(title)) > 0),
    description      text        NOT NULL DEFAULT '',
    status           text        NOT NULL DEFAULT 'not_started'
                                 CHECK (status IN ('not_started', 'in_progress', 'done')),
    percent_complete smallint    NOT NULL DEFAULT 0
                                 CHECK (percent_complete BETWEEN 0 AND 100),
    due_at           timestamptz,
    created_at       timestamptz NOT NULL DEFAULT now(),
    updated_at       timestamptz NOT NULL DEFAULT now(),
    started_at       timestamptz,
    completed_at     timestamptz,

    -- Mirrors Task.SetProgress in Go: the database refuses inconsistent rows
    -- even if some other client or a manual UPDATE bypasses the API.
    CONSTRAINT progress_matches_status CHECK (
        (status = 'not_started' AND percent_complete = 0)
     OR (status = 'in_progress' AND percent_complete BETWEEN 1 AND 99)
     OR (status = 'done'        AND percent_complete = 100)
    )
);
