"use client";

import Link from "next/link";
import { AlertTriangle } from "lucide-react";
import { AlertTypeBadge, MonitorStatusBadge } from "@/components/status-badge";
import { EmptyState } from "@/components/empty-state";
import { PageHeader } from "@/components/page-header";
import { QueryErrorState, QueryLoadingSkeleton } from "@/components/query-states";
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/card";
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@/components/ui/table";
import { useActiveOrganization } from "@/hooks/use-active-organization";
import { useMonitorChecks, useMonitors } from "@/hooks/use-monitors";
import { formatDateTime, formatRelativeTime } from "@/lib/format";
import { deriveIncidentsFromChecks } from "@/lib/monitor-metrics";

export function IncidentsPanel() {
  const { activeOrgId } = useActiveOrganization();
  const monitorsQuery = useMonitors(activeOrgId);
  const checksQuery = useMonitorChecks(activeOrgId);

  const monitors = monitorsQuery.data ?? [];
  const monitorsById = Object.fromEntries(monitors.map((m) => [m.id, m]));
  const incidents = deriveIncidentsFromChecks(checksQuery.data ?? [], monitorsById);

  const downMonitors = monitors.filter((m) => m.status === "down");

  return (
    <div className="flex flex-col gap-8">
      <PageHeader
        title="Incidents & alerts"
        description="Operational events from monitor state transitions. Email alert delivery is handled by the backend worker."
      />

      {monitorsQuery.isLoading || checksQuery.isLoading ? (
        <QueryLoadingSkeleton rows={4} />
      ) : monitorsQuery.error || checksQuery.error ? (
        <QueryErrorState
          error={monitorsQuery.error ?? checksQuery.error}
          onRetry={() => {
            void monitorsQuery.refetch();
            void checksQuery.refetch();
          }}
        />
      ) : (
        <>
          <section className="grid gap-4 md:grid-cols-2">
            <Card>
              <CardHeader>
                <CardTitle>Active down monitors</CardTitle>
                <CardDescription>Currently failing uptime checks</CardDescription>
              </CardHeader>
              <CardContent className="flex flex-col gap-2">
                {downMonitors.length === 0 ? (
                  <p className="text-sm text-muted-foreground">All monitors are operational.</p>
                ) : (
                  downMonitors.map((monitor) => (
                    <Link
                      key={monitor.id}
                      href={`/monitors/${monitor.id}`}
                      className="flex items-center justify-between rounded-md border px-3 py-2 hover:bg-muted/40"
                    >
                      <span className="font-medium">{monitor.name}</span>
                      <MonitorStatusBadge status={monitor.status} />
                    </Link>
                  ))
                )}
              </CardContent>
            </Card>

            <Card className="border-amber-500/20 bg-amber-500/5">
              <CardHeader>
                <CardTitle className="flex items-center gap-2">
                  <AlertTriangle className="size-4 text-amber-400" />
                  Alert API note
                </CardTitle>
              </CardHeader>
              <CardContent className="text-sm text-muted-foreground">
                The Go backend persists monitor and email alerts, but list endpoints are not
                exposed yet. This view derives incident history from{" "}
                <code className="rounded bg-muted px-1 py-0.5 text-xs">
                  GET /organizations/:orgID/monitor-checks
                </code>{" "}
                until alert routes ship.
              </CardContent>
            </Card>
          </section>

          <Card>
            <CardHeader>
              <CardTitle>Incident feed</CardTitle>
              <CardDescription>Down and recovery transitions across monitors</CardDescription>
            </CardHeader>
            <CardContent>
              {incidents.length === 0 ? (
                <EmptyState
                  title="No incidents recorded"
                  description="Incidents appear when checks transition between up and down states."
                />
              ) : (
                <Table>
                  <TableHeader>
                    <TableRow>
                      <TableHead>Event</TableHead>
                      <TableHead>Monitor</TableHead>
                      <TableHead>When</TableHead>
                    </TableRow>
                  </TableHeader>
                  <TableBody>
                    {incidents.map((incident) => {
                      const monitor = monitorsById[incident.monitorId];
                      return (
                        <TableRow key={incident.id}>
                          <TableCell>
                            <div className="flex items-center gap-2">
                              <AlertTypeBadge type={incident.type} />
                              <span className="text-sm">{incident.message}</span>
                            </div>
                          </TableCell>
                          <TableCell>
                            {monitor ? (
                              <Link
                                href={`/monitors/${monitor.id}`}
                                className="font-medium hover:underline"
                              >
                                {monitor.name}
                              </Link>
                            ) : (
                              "Unknown"
                            )}
                          </TableCell>
                          <TableCell>
                            <span title={formatDateTime(incident.startedAt)}>
                              {formatRelativeTime(incident.startedAt)}
                            </span>
                          </TableCell>
                        </TableRow>
                      );
                    })}
                  </TableBody>
                </Table>
              )}
            </CardContent>
          </Card>
        </>
      )}
    </div>
  );
}
