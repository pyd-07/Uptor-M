CREATE TABLE organization_members (
    user_id UUID NOT NULL
        REFERENCES users(id)
        ON DELETE CASCADE,
    organization_id UUID NOT NULL
        REFERENCES organizations(id)
        ON DELETE CASCADE,
    role TEXT NOT NULL DEFAULT 'member',
    joined_at TIMESTAMP NOT NULL DEFAULT NOW(),
    PRIMARY KEY(user_id, organization_id)
);