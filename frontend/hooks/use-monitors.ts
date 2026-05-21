"use client";

import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { useAuth } from "@/providers/auth-provider";
import * as monitorsApi from "@/services/monitors-api";
import type { CreateMonitorRequest, ListMonitorChecksQuery } from "@/types/api";

export const monitorKeys = {
  list: (orgId: string) => ["monitors", orgId] as const,
  checks: (orgId: string, query?: ListMonitorChecksQuery) =>
    ["monitor-checks", orgId, query ?? {}] as const,
};

export function useMonitors(orgId: string | null) {
  const { token } = useAuth();

  return useQuery({
    queryKey: monitorKeys.list(orgId ?? ""),
    queryFn: async () => {
      if (!token || !orgId) throw new Error("Missing auth or organization");
      const response = await monitorsApi.listMonitors(token, orgId, { limit: 100 });
      return response.monitors;
    },
    enabled: Boolean(token && orgId),
  });
}

export function useMonitorChecks(orgId: string | null, query?: ListMonitorChecksQuery) {
  const { token } = useAuth();

  return useQuery({
    queryKey: monitorKeys.checks(orgId ?? "", query),
    queryFn: async () => {
      if (!token || !orgId) throw new Error("Missing auth or organization");
      const response = await monitorsApi.listMonitorChecks(token, orgId, {
        limit: 200,
        ...query,
      });
      return response.checks;
    },
    enabled: Boolean(token && orgId),
  });
}

export function useCreateMonitor(orgId: string | null) {
  const { token } = useAuth();
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: (payload: CreateMonitorRequest) => {
      if (!token || !orgId) throw new Error("Missing auth or organization");
      return monitorsApi.createMonitor(token, orgId, payload);
    },
    onSuccess: () => {
      if (orgId) {
        void queryClient.invalidateQueries({ queryKey: monitorKeys.list(orgId) });
        void queryClient.invalidateQueries({ queryKey: ["monitor-checks", orgId] });
      }
    },
  });
}

export function useDeleteMonitor(orgId: string | null) {
  const { token } = useAuth();
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: (monitorId: string) => {
      if (!token || !orgId) throw new Error("Missing auth or organization");
      return monitorsApi.deleteMonitor(token, orgId, monitorId);
    },
    onSuccess: () => {
      if (orgId) {
        void queryClient.invalidateQueries({ queryKey: monitorKeys.list(orgId) });
        void queryClient.invalidateQueries({ queryKey: ["monitor-checks", orgId] });
      }
    },
  });
}
