/** Mirrors `internals/models` and `internals/dto` JSON shapes from the Go API. */

export type MonitorStatus = "up" | "down" | "unknown";
export type MonitorAlertType = "down" | "recovery";
export type OrganizationRole = "owner" | "admin" | "member" | "viewer";

export interface User {
  id: string;
  name: string;
  email: string;
  created_at: string;
}

export interface Organization {
  id: string;
  name: string;
  email: string;
  owner_id: string;
  created_at: string;
}

export interface OrganizationMember {
  user_id: string;
  organization_id: string;
  role: OrganizationRole;
  joined_at: string;
}

export interface Monitor {
  id: string;
  organization_id: string;
  name: string;
  url: string;
  status: MonitorStatus;
  status_code: number;
  interval_sec: number;
  timeout_ms: number;
  active: boolean;
  created_at: string;
}

export interface MonitorCheck {
  id: string;
  monitor_id: string;
  status: MonitorStatus;
  status_code: number;
  response_time_ms: number;
  error_message?: string | null;
  checked_at: string;
}

export interface MonitorAlert {
  id: string;
  organization_id: string;
  monitor_id: string;
  type: MonitorAlertType;
  message: string;
  created_at: string;
}

export interface ErrorResponse {
  error: string;
}

export interface MessageResponse {
  message: string;
}

export interface AuthResponse {
  token: string;
  user: User;
}

export interface SignUpRequest {
  name: string;
  email: string;
  password: string;
}

export interface SignInRequest {
  email: string;
  password: string;
}

export interface CreateOrganizationRequest {
  name: string;
  email: string;
}

export interface CreateMonitorRequest {
  name: string;
  url: string;
  interval_sec?: number;
  timeout_ms?: number;
}

export interface AddOrganizationMemberRequest {
  user_id: string;
  role: Exclude<OrganizationRole, "owner">;
}

export interface ListMonitorsQuery {
  limit?: number;
  offset?: number;
}

export interface ListMonitorChecksQuery {
  monitor_id?: string;
  limit?: number;
  offset?: number;
}
