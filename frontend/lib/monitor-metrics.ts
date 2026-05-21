import type { Monitor, MonitorCheck, MonitorStatus } from "@/types/api";

export interface UptimeSummary {
  total: number;
  up: number;
  down: number;
  unknown: number;
  uptimePercent: number;
}

export function summarizeMonitors(monitors: Monitor[]): UptimeSummary {
  const total = monitors.length;
  const up = monitors.filter((m) => m.status === "up").length;
  const down = monitors.filter((m) => m.status === "down").length;
  const unknown = monitors.filter((m) => m.status === "unknown").length;
  const uptimePercent = total === 0 ? 100 : (up / total) * 100;

  return { total, up, down, unknown, uptimePercent };
}

export function checksForMonitor(checks: MonitorCheck[], monitorId: string): MonitorCheck[] {
  return checks
    .filter((c) => c.monitor_id === monitorId)
    .sort((a, b) => new Date(b.checked_at).getTime() - new Date(a.checked_at).getTime());
}

export interface DerivedIncident {
  id: string;
  monitorId: string;
  type: "down" | "recovery";
  status: MonitorStatus;
  message: string;
  startedAt: string;
}

/** Derives incident-like events from check history until alert API endpoints exist. */
export function deriveIncidentsFromChecks(
  checks: MonitorCheck[],
  monitorsById: Record<string, Monitor>,
): DerivedIncident[] {
  const byMonitor = new Map<string, MonitorCheck[]>();

  for (const check of checks) {
    const list = byMonitor.get(check.monitor_id) ?? [];
    list.push(check);
    byMonitor.set(check.monitor_id, list);
  }

  const incidents: DerivedIncident[] = [];

  for (const [monitorId, monitorChecks] of byMonitor) {
    const sorted = [...monitorChecks].sort(
      (a, b) => new Date(a.checked_at).getTime() - new Date(b.checked_at).getTime(),
    );

    let previous: MonitorStatus | null = null;
    for (const check of sorted) {
      if (previous === null) {
        previous = check.status;
        continue;
      }

      if (check.status === "down" && previous !== "down") {
        const monitor = monitorsById[monitorId];
        incidents.push({
          id: `${check.id}-down`,
          monitorId,
          type: "down",
          status: "down",
          message: monitor
            ? `${monitor.name} failed an uptime check`
            : "Monitor failed an uptime check",
          startedAt: check.checked_at,
        });
      }

      if (check.status === "up" && previous === "down") {
        const monitor = monitorsById[monitorId];
        incidents.push({
          id: `${check.id}-recovery`,
          monitorId,
          type: "recovery",
          status: "up",
          message: monitor
            ? `${monitor.name} recovered`
            : "Monitor recovered",
          startedAt: check.checked_at,
        });
      }

      previous = check.status;
    }
  }

  return incidents.sort(
    (a, b) => new Date(b.startedAt).getTime() - new Date(a.startedAt).getTime(),
  );
}

export function responseTimeSeries(checks: MonitorCheck[]) {
  return [...checks]
    .sort((a, b) => new Date(a.checked_at).getTime() - new Date(b.checked_at).getTime())
    .slice(-48)
    .map((check) => ({
      at: check.checked_at,
      label: new Intl.DateTimeFormat(undefined, {
        hour: "2-digit",
        minute: "2-digit",
      }).format(new Date(check.checked_at)),
      ms: check.response_time_ms,
      status: check.status,
    }));
}
