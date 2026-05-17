-- Drop existing email unique constraint if it exists
ALTER TABLE organizations
DROP CONSTRAINT IF EXISTS organizations_email_key;

-- Add composite unique constraint on (name, email)
ALTER TABLE organizations
ADD CONSTRAINT unique_org_name_email UNIQUE (name, email);
