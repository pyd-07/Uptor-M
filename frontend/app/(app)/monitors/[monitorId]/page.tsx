import { MonitorDetail } from "@/features/monitors/monitor-detail";

interface MonitorDetailPageProps {
  params: Promise<{ monitorId: string }>;
}

export default async function MonitorDetailPage({ params }: MonitorDetailPageProps) {
  const { monitorId } = await params;
  return <MonitorDetail monitorId={monitorId} />;
}
