"use client";

import { useMemo } from "react";
import Link from "next/link";
import {
  CartesianGrid,
  Line,
  LineChart,
  ResponsiveContainer,
  Tooltip,
  XAxis,
  YAxis,
} from "recharts";
import { ArrowLeft } from "lucide-react";
import { MonitorStatusBadge } from "@/components/status-badge";
import { PageHeader } from "@/components/page-header";
import { QueryErrorState, QueryLoadingSkeleton } from "@/components/query-states";
import { Button } from "@/components/ui/button";
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/card";
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@/components/ui/table";
import { useMonitorChecks, useMonitors } from "@/hooks/use-monitors";
import { useActiveOrganization } from "@/hooks/use-active-organization";
import { formatDateTime, formatDurationMs } from "@/lib/format";
import { checksForMonitor, responseTimeSeries } from "@/lib/monitor-metrics";

interface MonitorDetailProps {
  monitorId: string;
}

export function MonitorDetail({ monitorId }: MonitorDetailProps) {
  const { activeOrgId } = useActiveOrganization();
  const monitorsQuery = useMonitors(activeOrgId);
  const checksQuery = useMonitorChecks(activeOrgId, { monitor_id: monitorId, limit: 200 });

  const monitor = monitorsQuery.data?.find((m) => m.id === monitorId);
  const checks = useMemo(
    () => checksForMonitor(checksQuery.data ?? [], monitorId),
    [checksQuery.data, monitorId],
  );
  const chartData = useMemo(() => responseTimeSeries(checks), [checks]);

  if (monitorsQuery.isLoading || checksQuery.isLoading) {
    return <QueryLoadingSkeleton rows={4} />;
  }

  if (monitorsQuery.error || checksQuery.error) {
    return (
      <QueryErrorState
        error={monitorsQuery.error ?? checksQuery.error}
        onRetry={() => {
          void monitorsQuery.refetch();
          void checksQuery.refetch();
        }}
      />
    );
  }

  if (!monitor) {
    return (
      <div className="flex flex-col gap-4">
        <Button variant="ghost" size="sm" asChild>
          <Link href="/monitors">
            <ArrowLeft />
            Back to monitors
          </Link>
        </Button>
        <p className="text-muted-foreground">Monitor not found in the active organization.</p>
      </div>
    );
  }

  return (
    <div className="flex flex-col gap-8">
      <PageHeader
        title={monitor.name}
        description={monitor.url}
        actions={<MonitorStatusBadge status={monitor.status} />}
      />

      <div className="grid gap-4 md:grid-cols-3">
        <Stat label="HTTP status" value={monitor.status_code ? String(monitor.status_code) : "—"} />
        <Stat label="Interval" value={`${monitor.interval_sec}s`} />
        <Stat label="Timeout" value={`${monitor.timeout_ms}ms`} />
      </div>

      <Card>
        <CardHeader>
          <CardTitle>Response time</CardTitle>
          <CardDescription>Recent check latency (last 48 samples)</CardDescription>
        </CardHeader>
        <CardContent className="h-72">
          {chartData.length === 0 ? (
            <p className="text-sm text-muted-foreground">No check history yet.</p>
          ) : (
            <ResponsiveContainer width="100%" height="100%">
              <LineChart data={chartData}>
                <CartesianGrid strokeDasharray="3 3" className="stroke-border/60" />
                <XAxis dataKey="label" tick={{ fontSize: 11 }} />
                <YAxis tick={{ fontSize: 11 }} unit="ms" />
                <Tooltip
                  formatter={(value) => [
                    formatDurationMs(Number(value ?? 0)),
                    "Latency",
                  ]}
                  labelFormatter={(_, payload) =>
                    payload?.[0]?.payload?.at
                      ? formatDateTime(String(payload[0].payload.at))
                      : ""
                  }
                />
                <Line
                  type="monotone"
                  dataKey="ms"
                  stroke="var(--chart-1)"
                  strokeWidth={2}
                  dot={false}
                />
              </LineChart>
            </ResponsiveContainer>
          )}
        </CardContent>
      </Card>

      <Card>
        <CardHeader>
          <CardTitle>Status timeline</CardTitle>
          <CardDescription>Chronological check results</CardDescription>
        </CardHeader>
        <CardContent className="flex flex-col gap-2">
          {checks.slice(0, 12).map((check) => (
            <div
              key={check.id}
              className="flex items-center justify-between rounded-md border px-3 py-2 text-sm"
            >
              <div className="flex items-center gap-3">
                <MonitorStatusBadge status={check.status} />
                <span className="text-muted-foreground">{formatDateTime(check.checked_at)}</span>
              </div>
              <span className="tabular-nums">{formatDurationMs(check.response_time_ms)}</span>
            </div>
          ))}
        </CardContent>
      </Card>

      <Card>
        <CardHeader>
          <CardTitle>Check history</CardTitle>
        </CardHeader>
        <CardContent>
          <Table>
            <TableHeader>
              <TableRow>
                <TableHead>Time</TableHead>
                <TableHead>Status</TableHead>
                <TableHead>Code</TableHead>
                <TableHead>Latency</TableHead>
                <TableHead>Error</TableHead>
              </TableRow>
            </TableHeader>
            <TableBody>
              {checks.map((check) => (
                <TableRow key={check.id}>
                  <TableCell>{formatDateTime(check.checked_at)}</TableCell>
                  <TableCell>
                    <MonitorStatusBadge status={check.status} />
                  </TableCell>
                  <TableCell>{check.status_code || "—"}</TableCell>
                  <TableCell>{formatDurationMs(check.response_time_ms)}</TableCell>
                  <TableCell className="max-w-xs truncate text-muted-foreground">
                    {check.error_message ?? "—"}
                  </TableCell>
                </TableRow>
              ))}
            </TableBody>
          </Table>
        </CardContent>
      </Card>
    </div>
  );
}

function Stat({ label, value }: { label: string; value: string }) {
  return (
    <Card>
      <CardHeader className="pb-2">
        <CardDescription>{label}</CardDescription>
        <CardTitle className="text-xl tabular-nums">{value}</CardTitle>
      </CardHeader>
    </Card>
  );
}
