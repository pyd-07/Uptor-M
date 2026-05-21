"use client";

import Link from "next/link";
import { ArrowRight, Plus, Radar } from "lucide-react";
import { MonitorStatusBadge } from "@/components/status-badge";
import { EmptyState } from "@/components/empty-state";
import { PageHeader } from "@/components/page-header";
import { QueryErrorState, QueryLoadingSkeleton } from "@/components/query-states";
import { Button } from "@/components/ui/button";
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/card";
import { useActiveOrganization } from "@/hooks/use-active-organization";
import { useMonitorChecks, useMonitors } from "@/hooks/use-monitors";
import { formatPercent, formatRelativeTime } from "@/lib/format";
import { deriveIncidentsFromChecks, summarizeMonitors } from "@/lib/monitor-metrics";
import { canCreateMonitor } from "@/lib/permissions";
import { CreateMonitorDialog } from "@/features/monitors/create-monitor-dialog";

export function DashboardOverview() {
  const { activeOrgId, activeOrganization, role } = useActiveOrganization();
  const monitorsQuery = useMonitors(activeOrgId);
  const checksQuery = useMonitorChecks(activeOrgId);

  const monitors = monitorsQuery.data ?? [];
  const summary = summarizeMonitors(monitors);
  const monitorsById = Object.fromEntries(monitors.map((m) => [m.id, m]));
  const incidents = deriveIncidentsFromChecks(checksQuery.data ?? [], monitorsById).slice(0, 6);

  return (
    <div className="flex flex-col gap-8">
      <PageHeader
        title="Dashboard"
        description={
          activeOrganization
            ? `Operational overview for ${activeOrganization.name}`
            : "Select or create an organization to begin"
        }
        actions={
          canCreateMonitor(role) && activeOrgId ? (
            <CreateMonitorDialog orgId={activeOrgId} />
          ) : null
        }
      />

      {monitorsQuery.isLoading || checksQuery.isLoading ? (
        <QueryLoadingSkeleton rows={4} />
      ) : monitorsQuery.error ? (
        <QueryErrorState error={monitorsQuery.error} onRetry={() => monitorsQuery.refetch()} />
      ) : (
        <>
          <section className="grid gap-4 md:grid-cols-2 xl:grid-cols-4">
            <MetricCard label="Monitors" value={String(summary.total)} hint="Active endpoints" />
            <MetricCard
              label="Operational"
              value={formatPercent(summary.uptimePercent)}
              hint={`${summary.up} up`}
            />
            <MetricCard label="Down" value={String(summary.down)} hint="Needs attention" />
            <MetricCard label="Unknown" value={String(summary.unknown)} hint="Awaiting first check" />
          </section>

          <section className="grid gap-6 xl:grid-cols-[1.4fr_1fr]">
            <Card>
              <CardHeader className="flex flex-row items-center justify-between">
                <div>
                  <CardTitle>Monitor health</CardTitle>
                  <CardDescription>Current status across your fleet</CardDescription>
                </div>
                <Button variant="ghost" size="sm" asChild>
                  <Link href="/monitors">
                    View all
                    <ArrowRight />
                  </Link>
                </Button>
              </CardHeader>
              <CardContent className="flex flex-col gap-2">
                {monitors.length === 0 ? (
                  <EmptyState
                    icon={<Radar className="size-8" />}
                    title="No monitors yet"
                    description="Create your first HTTP monitor to start collecting uptime checks."
                    action={
                      canCreateMonitor(role) && activeOrgId ? (
                        <CreateMonitorDialog orgId={activeOrgId} triggerLabel="Add monitor" />
                      ) : undefined
                    }
                  />
                ) : (
                  monitors.slice(0, 8).map((monitor) => (
                    <Link
                      key={monitor.id}
                      href={`/monitors/${monitor.id}`}
                      className="flex items-center justify-between rounded-lg border px-4 py-3 transition-colors hover:bg-muted/40"
                    >
                      <div className="min-w-0">
                        <p className="truncate font-medium">{monitor.name}</p>
                        <p className="truncate text-xs text-muted-foreground">{monitor.url}</p>
                      </div>
                      <MonitorStatusBadge status={monitor.status} />
                    </Link>
                  ))
                )}
              </CardContent>
            </Card>

            <Card>
              <CardHeader>
                <CardTitle>Recent incidents</CardTitle>
                <CardDescription>
                  Derived from monitor check transitions (alert API pending)
                </CardDescription>
              </CardHeader>
              <CardContent className="flex flex-col gap-3">
                {incidents.length === 0 ? (
                  <p className="text-sm text-muted-foreground">No recent down or recovery events.</p>
                ) : (
                  incidents.map((incident) => (
                    <div key={incident.id} className="rounded-lg border px-3 py-2">
                      <p className="text-sm font-medium">{incident.message}</p>
                      <p className="text-xs text-muted-foreground">
                        {formatRelativeTime(incident.startedAt)}
                      </p>
                    </div>
                  ))
                )}
                <Button variant="outline" size="sm" asChild>
                  <Link href="/incidents">Open incidents</Link>
                </Button>
              </CardContent>
            </Card>
          </section>

          <Card>
            <CardHeader className="flex flex-row items-center justify-between">
              <div>
                <CardTitle>Quick actions</CardTitle>
                <CardDescription>Common workflows for on-call response</CardDescription>
              </div>
            </CardHeader>
            <CardContent className="flex flex-wrap gap-2">
              {canCreateMonitor(role) && activeOrgId ? (
                <CreateMonitorDialog orgId={activeOrgId} triggerLabel="New monitor" />
              ) : null}
              <Button variant="outline" asChild>
                <Link href="/monitors">
                  <Radar />
                  Browse monitors
                </Link>
              </Button>
              <Button variant="outline" asChild>
                <Link href="/organizations">
                  <Plus />
                  Manage organizations
                </Link>
              </Button>
            </CardContent>
          </Card>
        </>
      )}
    </div>
  );
}

function MetricCard({
  label,
  value,
  hint,
}: {
  label: string;
  value: string;
  hint: string;
}) {
  return (
    <Card>
      <CardHeader className="pb-2">
        <CardDescription>{label}</CardDescription>
        <CardTitle className="text-3xl font-semibold tabular-nums">{value}</CardTitle>
      </CardHeader>
      <CardContent>
        <p className="text-xs text-muted-foreground">{hint}</p>
      </CardContent>
    </Card>
  );
}
