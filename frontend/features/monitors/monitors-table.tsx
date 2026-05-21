"use client";

import Link from "next/link";
import { Trash2 } from "lucide-react";
import { toast } from "sonner";
import { MonitorStatusBadge } from "@/components/status-badge";
import { EmptyState } from "@/components/empty-state";
import { QueryErrorState, QueryLoadingSkeleton } from "@/components/query-states";
import { Button } from "@/components/ui/button";
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@/components/ui/table";
import { useDeleteMonitor, useMonitors } from "@/hooks/use-monitors";
import { formatRelativeTime } from "@/lib/format";
import { ApiError } from "@/lib/api-error";
import { canDeleteMonitor } from "@/lib/permissions";
import type { OrganizationRole } from "@/types/api";

interface MonitorsTableProps {
  orgId: string | null;
  role: OrganizationRole | null;
}

export function MonitorsTable({ orgId, role }: MonitorsTableProps) {
  const monitorsQuery = useMonitors(orgId);
  const deleteMonitor = useDeleteMonitor(orgId);

  if (monitorsQuery.isLoading) return <QueryLoadingSkeleton rows={5} />;
  if (monitorsQuery.error) {
    return (
      <QueryErrorState error={monitorsQuery.error} onRetry={() => monitorsQuery.refetch()} />
    );
  }

  const monitors = monitorsQuery.data ?? [];

  if (monitors.length === 0) {
    return (
      <EmptyState
        title="No monitors"
        description="Create a monitor to start tracking HTTP availability and latency."
      />
    );
  }

  async function handleDelete(monitorId: string, name: string) {
    if (!confirm(`Delete monitor "${name}"?`)) return;
    try {
      await deleteMonitor.mutateAsync(monitorId);
      toast.success("Monitor deleted");
    } catch (error) {
      toast.error(error instanceof ApiError ? error.message : "Delete failed");
    }
  }

  return (
    <Table>
      <TableHeader>
        <TableRow>
          <TableHead>Name</TableHead>
          <TableHead>Status</TableHead>
          <TableHead>Interval</TableHead>
          <TableHead>Created</TableHead>
          <TableHead className="text-right">Actions</TableHead>
        </TableRow>
      </TableHeader>
      <TableBody>
        {monitors.map((monitor) => (
          <TableRow key={monitor.id}>
            <TableCell>
              <Link href={`/monitors/${monitor.id}`} className="font-medium hover:underline">
                {monitor.name}
              </Link>
              <p className="text-xs text-muted-foreground">{monitor.url}</p>
            </TableCell>
            <TableCell>
              <MonitorStatusBadge status={monitor.status} />
            </TableCell>
            <TableCell>{monitor.interval_sec}s</TableCell>
            <TableCell>{formatRelativeTime(monitor.created_at)}</TableCell>
            <TableCell className="text-right">
              {canDeleteMonitor(role) ? (
                <Button
                  variant="ghost"
                  size="icon"
                  onClick={() => handleDelete(monitor.id, monitor.name)}
                  disabled={deleteMonitor.isPending}
                >
                  <Trash2 />
                </Button>
              ) : null}
            </TableCell>
          </TableRow>
        ))}
      </TableBody>
    </Table>
  );
}
