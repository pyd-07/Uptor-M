ALTER TABLE monitor_checks
ADD COLUMN status TEXT NOT NULL DEFAULT 'unknown',
ADD CONSTRAINT monitor_checks_status_check
	CHECK (status IN ('up', 'down', 'unknown'));
