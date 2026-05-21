"use client";

import { useEffect, useMemo } from "react";
import { useAuth } from "@/providers/auth-provider";
import { useOrganizations } from "@/hooks/use-organizations";
import { inferOrganizationRole } from "@/lib/permissions";

export function useActiveOrganization() {
  const { user, activeOrgId, setActiveOrgId, isReady } = useAuth();
  const organizationsQuery = useOrganizations();

  const organizations = organizationsQuery.data ?? [];

  useEffect(() => {
    if (!isReady || organizations.length === 0) return;
    const stillValid = organizations.some((org) => org.id === activeOrgId);
    if (!activeOrgId || !stillValid) {
      setActiveOrgId(organizations[0].id);
    }
  }, [isReady, organizations, activeOrgId, setActiveOrgId]);

  const activeOrganization = useMemo(
    () => organizations.find((org) => org.id === activeOrgId) ?? null,
    [organizations, activeOrgId],
  );

  const role = useMemo(
    () =>
      activeOrganization ? inferOrganizationRole(activeOrganization, user) : null,
    [activeOrganization, user],
  );

  return {
    organizations,
    activeOrganization,
    activeOrgId,
    setActiveOrgId,
    role,
    isLoading: organizationsQuery.isLoading,
    error: organizationsQuery.error,
    refetch: organizationsQuery.refetch,
  };
}
