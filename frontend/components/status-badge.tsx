import { Badge } from "@/components/ui/badge";
import type { MonitorAlertType, MonitorStatus } from "@/types/api";

const statusVariant: Record<MonitorStatus, "success" | "danger" | "warning"> = {
  up: "success",
  down: "danger",
  unknown: "warning",
};

const alertVariant: Record<MonitorAlertType, "danger" | "success"> = {
  down: "danger",
  recovery: "success",
};

export function MonitorStatusBadge({ status }: { status: MonitorStatus }) {
  return (
    <Badge variant={statusVariant[status]} className="capitalize">
      {status}
    </Badge>
  );
}

export function AlertTypeBadge({ type }: { type: MonitorAlertType }) {
  return (
    <Badge variant={alertVariant[type]} className="capitalize">
      {type}
    </Badge>
  );
}
