"use client";

import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { useAuth } from "@/providers/auth-provider";
import * as organizationsApi from "@/services/organizations-api";
import type { CreateOrganizationRequest } from "@/types/api";

export const organizationKeys = {
  all: ["organizations"] as const,
};

export function useOrganizations() {
  const { token } = useAuth();

  return useQuery({
    queryKey: organizationKeys.all,
    queryFn: async () => {
      if (!token) throw new Error("Not authenticated");
      const response = await organizationsApi.listOrganizations(token);
      return response.organizations;
    },
    enabled: Boolean(token),
  });
}

export function useCreateOrganization() {
  const { token } = useAuth();
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: (payload: CreateOrganizationRequest) => {
      if (!token) throw new Error("Not authenticated");
      return organizationsApi.createOrganization(token, payload);
    },
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: organizationKeys.all });
    },
  });
}
