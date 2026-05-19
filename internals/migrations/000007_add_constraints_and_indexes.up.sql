CREATE INDEX idx_monitor_checks_monitor_id_checked_at
ON monitor_checks (monitor_id, checked_at DESC);

CREATE INDEX idx_monitors_organization_id_created_at
ON monitors (organization_id, created_at DESC);

CREATE INDEX idx_monitors_active
ON monitors (active)
WHERE active = TRUE;

CREATE INDEX idx_users_email
ON users (email);

CREATE INDEX idx_organizations_owner_id
ON organizations (owner_id);

CREATE INDEX idx_organization_members_user_id
ON organization_members (user_id);

CREATE INDEX idx_organization_members_org_id
ON organization_members (organization_id);
