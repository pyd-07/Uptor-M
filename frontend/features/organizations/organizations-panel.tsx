"use client";

import { useState } from "react";
import { useForm } from "react-hook-form";
import { z } from "zod";
import { zodResolver } from "@hookform/resolvers/zod";
import { Building2, Plus } from "lucide-react";
import { toast } from "sonner";
import { PageHeader } from "@/components/page-header";
import { QueryErrorState, QueryLoadingSkeleton } from "@/components/query-states";
import { Button } from "@/components/ui/button";
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/card";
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
import { useActiveOrganization } from "@/hooks/use-active-organization";
import { useCreateOrganization } from "@/hooks/use-organizations";
import { useAuth } from "@/providers/auth-provider";
import { inferOrganizationRole } from "@/lib/permissions";
import { ApiError } from "@/lib/api-error";
import { formatDateTime } from "@/lib/format";

const schema = z.object({
  name: z.string().min(2),
  email: z.string().email(),
});

type FormValues = z.infer<typeof schema>;

export function OrganizationsPanel() {
  const { user } = useAuth();
  const { organizations, isLoading, error, refetch } = useActiveOrganization();
  const createOrg = useCreateOrganization();
  const [open, setOpen] = useState(false);

  const form = useForm<FormValues>({
    resolver: zodResolver(schema),
    defaultValues: { name: "", email: user?.email ?? "" },
  });

  async function onSubmit(values: FormValues) {
    try {
      await createOrg.mutateAsync(values);
      toast.success("Organization created");
      form.reset({ name: "", email: user?.email ?? "" });
      setOpen(false);
    } catch (err) {
      toast.error(err instanceof ApiError ? err.message : "Failed to create organization");
    }
  }

  return (
    <div className="flex flex-col gap-8">
      <PageHeader
        title="Organizations"
        description="Monitors and checks are scoped to an organization membership."
        actions={
          <Dialog open={open} onOpenChange={setOpen}>
            <DialogTrigger asChild>
              <Button>
                <Plus />
                New organization
              </Button>
            </DialogTrigger>
            <DialogContent>
              <DialogHeader>
                <DialogTitle>Create organization</DialogTitle>
                <DialogDescription>
                  You become the owner. Alert emails route to the organization email.
                </DialogDescription>
              </DialogHeader>
              <form className="flex flex-col gap-4" onSubmit={form.handleSubmit(onSubmit)}>
                <div className="flex flex-col gap-2">
                  <Label htmlFor="org-name">Name</Label>
                  <Input id="org-name" {...form.register("name")} />
                </div>
                <div className="flex flex-col gap-2">
                  <Label htmlFor="org-email">Alert email</Label>
                  <Input id="org-email" type="email" {...form.register("email")} />
                </div>
                <Button type="submit" disabled={createOrg.isPending}>
                  Create
                </Button>
              </form>
            </DialogContent>
          </Dialog>
        }
      />

      {isLoading ? (
        <QueryLoadingSkeleton rows={3} />
      ) : error ? (
        <QueryErrorState error={error} onRetry={() => refetch()} />
      ) : (
        <div className="grid gap-4 md:grid-cols-2">
          {organizations.map((org) => {
            const role = inferOrganizationRole(org, user);
            return (
              <Card key={org.id}>
                <CardHeader>
                  <CardTitle className="flex items-center gap-2">
                    <Building2 className="size-4 text-primary" />
                    {org.name}
                  </CardTitle>
                  <CardDescription>{org.email}</CardDescription>
                </CardHeader>
                <CardContent className="flex flex-col gap-1 text-sm text-muted-foreground">
                  <p>
                    Role: <span className="font-medium text-foreground capitalize">{role}</span>
                  </p>
                  <p>Created {formatDateTime(org.created_at)}</p>
                </CardContent>
              </Card>
            );
          })}
        </div>
      )}
    </div>
  );
}
