"use client";

import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select";
import { Skeleton } from "@/components/ui/skeleton";
import { useActiveOrganization } from "@/hooks/use-active-organization";

export function OrgSwitcher() {
  const { organizations, activeOrgId, setActiveOrgId, isLoading } = useActiveOrganization();

  if (isLoading) {
    return <Skeleton className="h-9 w-full" />;
  }

  if (organizations.length === 0) {
    return (
      <p className="rounded-md border border-dashed px-3 py-2 text-xs text-muted-foreground">
        No organization yet
      </p>
    );
  }

  return (
    <Select value={activeOrgId ?? undefined} onValueChange={setActiveOrgId}>
      <SelectTrigger aria-label="Select organization">
        <SelectValue placeholder="Organization" />
      </SelectTrigger>
      <SelectContent>
        {organizations.map((org) => (
          <SelectItem key={org.id} value={org.id}>
            {org.name}
          </SelectItem>
        ))}
      </SelectContent>
    </Select>
  );
}
