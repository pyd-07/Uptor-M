ALTER TABLE organizations
DROP CONSTRAINT IF EXISTS unique_org_name_email;

-- Re-add the original email unique constraint
ALTER TABLE organizations
ADD CONSTRAINT organizations_email_key UNIQUE (email);