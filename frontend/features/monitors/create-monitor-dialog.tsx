"use client";

import { useState } from "react";
import { useForm } from "react-hook-form";
import { z } from "zod";
import { zodResolver } from "@hookform/resolvers/zod";
import { Plus } from "lucide-react";
import { toast } from "sonner";
import { Button } from "@/components/ui/button";
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogHeader,
  DialogTitle,
  DialogTrigger,
} from "@/components/ui/dialog";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { useCreateMonitor } from "@/hooks/use-monitors";
import { ApiError } from "@/lib/api-error";
import {
  DEFAULT_MONITOR_INTERVAL_SEC,
  DEFAULT_MONITOR_TIMEOUT_MS,
} from "@/lib/constants";

const schema = z.object({
  name: z.string().min(2, "Name is required"),
  url: z.string().url("Enter a valid URL"),
  interval_sec: z.number().min(30),
  timeout_ms: z.number().min(100),
});

type FormValues = z.infer<typeof schema>;

interface CreateMonitorDialogProps {
  orgId: string;
  triggerLabel?: string;
}

export function CreateMonitorDialog({
  orgId,
  triggerLabel = "New monitor",
}: CreateMonitorDialogProps) {
  const [open, setOpen] = useState(false);
  const createMonitor = useCreateMonitor(orgId);

  const form = useForm<FormValues>({
    resolver: zodResolver(schema),
    defaultValues: {
      name: "",
      url: "https://",
      interval_sec: DEFAULT_MONITOR_INTERVAL_SEC,
      timeout_ms: DEFAULT_MONITOR_TIMEOUT_MS,
    },
  });

  async function onSubmit(values: FormValues) {
    try {
      await createMonitor.mutateAsync({
        name: values.name,
        url: values.url,
        interval_sec: values.interval_sec,
        timeout_ms: values.timeout_ms,
      });
      toast.success("Monitor created");
      form.reset();
      setOpen(false);
    } catch (error) {
      toast.error(error instanceof ApiError ? error.message : "Failed to create monitor");
    }
  }

  return (
    <Dialog open={open} onOpenChange={setOpen}>
      <DialogTrigger asChild>
        <Button>
          <Plus />
          {triggerLabel}
        </Button>
      </DialogTrigger>
      <DialogContent>
        <DialogHeader>
          <DialogTitle>Create monitor</DialogTitle>
          <DialogDescription>
            HTTP uptime checks run on the interval configured by your organization worker.
          </DialogDescription>
        </DialogHeader>
        <form className="flex flex-col gap-4" onSubmit={form.handleSubmit(onSubmit)}>
          <div className="flex flex-col gap-2">
            <Label htmlFor="monitor-name">Name</Label>
            <Input id="monitor-name" {...form.register("name")} />
          </div>
          <div className="flex flex-col gap-2">
            <Label htmlFor="monitor-url">URL</Label>
            <Input id="monitor-url" {...form.register("url")} />
          </div>
          <div className="grid gap-4 sm:grid-cols-2">
            <div className="flex flex-col gap-2">
              <Label htmlFor="interval">Interval (sec)</Label>
              <Input id="interval" type="number" {...form.register("interval_sec")} />
            </div>
            <div className="flex flex-col gap-2">
              <Label htmlFor="timeout">Timeout (ms)</Label>
              <Input id="timeout" type="number" {...form.register("timeout_ms")} />
            </div>
          </div>
          <Button type="submit" disabled={createMonitor.isPending}>
            {createMonitor.isPending ? "Creating…" : "Create monitor"}
          </Button>
        </form>
      </DialogContent>
    </Dialog>
  );
}
