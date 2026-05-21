CREATE TABLE monitor_alerts (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    organization_id UUID NOT NULL
        REFERENCES organizations(id)
        ON DELETE CASCADE,
    monitor_id UUID NOT NULL
        REFERENCES monitors(id)
        ON DELETE CASCADE,
    type TEXT NOT NULL,
    message TEXT NOT NULL,
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    CONSTRAINT monitor_alerts_type_check
        CHECK (type IN ('down', 'recovery'))
);

CREATE TABLE email_alerts (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    alert_id UUID NOT NULL
        REFERENCES monitor_alerts(id)
        ON DELETE CASCADE,
    recipient_email TEXT NOT NULL,
    status TEXT NOT NULL DEFAULT 'pending',
    attempts INT NOT NULL DEFAULT 0,
    last_error TEXT,
    sent_at TIMESTAMP,
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    CONSTRAINT email_alerts_status_check
        CHECK (status IN ('pending', 'sent', 'failed')),
    CONSTRAINT email_alerts_attempts_check
        CHECK (attempts >= 0)
);

CREATE INDEX idx_monitor_alerts_monitor_id_created_at
ON monitor_alerts (monitor_id, created_at DESC);

CREATE INDEX idx_monitor_alerts_organization_id_created_at
ON monitor_alerts (organization_id, created_at DESC);

CREATE INDEX idx_email_alerts_alert_id
ON email_alerts (alert_id);

CREATE INDEX idx_email_alerts_pending_created_at
ON email_alerts (created_at)
WHERE status = 'pending';
