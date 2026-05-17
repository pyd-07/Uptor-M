CREATE TABLE monitor_checks (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    monitor_id UUID NOT NULL
        REFERENCES monitors(id)
        ON DELETE CASCADE,
    status_code INT NOT NULL,
    response_time_ms INT NOT NULL,
    error_message TEXT,
    checked_at TIMESTAMP NOT NULL DEFAULT NOW()
);