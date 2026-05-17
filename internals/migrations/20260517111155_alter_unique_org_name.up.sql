ALTER TABLE organizations
ADD CONSTRAINT unique_org_name UNIQUE (name);
