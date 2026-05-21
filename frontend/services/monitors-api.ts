import { apiRequest } from "@/services/api-client";
import type {
  CreateMonitorRequest,
  ListMonitorChecksQuery,
  ListMonitorsQuery,
  MessageResponse,
  Monitor,
  MonitorCheck,
} from "@/types/api";

export function listMonitors(token: string, orgId: string, query?: ListMonitorsQuery) {
  return apiRequest<{ monitors: Monitor[] }>(`/organizations/${orgId}/monitors`, {
    token,
    params: query as Record<string, string | number | undefined>,
  });
}

export function createMonitor(token: string, orgId: string, payload: CreateMonitorRequest) {
  return apiRequest<{ monitor: Monitor }>(`/organizations/${orgId}/monitors`, {
    method: "POST",
    token,
    body: payload,
  });
}

export function deleteMonitor(token: string, orgId: string, monitorId: string) {
  return apiRequest<MessageResponse>(`/organizations/${orgId}/monitors/${monitorId}`, {
    method: "DELETE",
    token,
  });
}

export function listMonitorChecks(
  token: string,
  orgId: string,
  query?: ListMonitorChecksQuery,
) {
  return apiRequest<{ checks: MonitorCheck[] }>(`/organizations/${orgId}/monitor-checks`, {
    token,
    params: query as Record<string, string | number | undefined>,
  });
}
