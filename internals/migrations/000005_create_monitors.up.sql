CREATE TABLE monitors (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    organization_id UUID NOT NULL
        REFERENCES organizations(id)
        ON DELETE CASCADE,
    name TEXT NOT NULL,
    url TEXT NOT NULL,
    status TEXT NOT NULL DEFAULT 'unknown',
    status_code INT DEFAULT 0,
    interval_sec INT NOT NULL DEFAULT 300,
    timeout_ms INT NOT NULL DEFAULT 5000,
    active BOOLEAN NOT NULL DEFAULT TRUE,
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    CONSTRAINT monitors_interval_sec_check CHECK (interval_sec >= 30),
    CONSTRAINT monitors_timeout_ms_check CHECK (timeout_ms >= 100),
    CONSTRAINT unique_monitor_name_org
        UNIQUE(name, organization_id)
);
