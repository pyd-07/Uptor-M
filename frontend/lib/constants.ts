export const API_URL =
  process.env.NEXT_PUBLIC_API_URL?.replace(/\/$/, "") ?? "http://localhost:8080";

export const AUTH_TOKEN_KEY = "uptor_auth_token";
export const ACTIVE_ORG_KEY = "uptor_active_org_id";

export const MONITOR_STATUSES = ["up", "down", "unknown"] as const;
export const ALERT_TYPES = ["down", "recovery"] as const;
export const ORG_ROLES = ["owner", "admin", "member", "viewer"] as const;

export const DEFAULT_MONITOR_INTERVAL_SEC = 300;
export const DEFAULT_MONITOR_TIMEOUT_MS = 5000;
