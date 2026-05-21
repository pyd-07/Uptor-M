"use client";

import { PageHeader } from "@/components/page-header";
import { CreateMonitorDialog } from "@/features/monitors/create-monitor-dialog";
import { MonitorsTable } from "@/features/monitors/monitors-table";
import { useActiveOrganization } from "@/hooks/use-active-organization";
import { canCreateMonitor } from "@/lib/permissions";

export default function MonitorsPage() {
  const { activeOrgId, role } = useActiveOrganization();

  return (
    <div className="flex flex-col gap-8">
      <PageHeader
        title="Monitors"
        description="HTTP uptime endpoints scoped to the active organization"
        actions={
          canCreateMonitor(role) && activeOrgId ? (
            <CreateMonitorDialog orgId={activeOrgId} />
          ) : null
        }
      />
      <MonitorsTable orgId={activeOrgId} role={role} />
    </div>
  );
}
