import type { Organization, OrganizationRole, User } from "@/types/api";

/** Backend list orgs without role; infer owner from owner_id until API returns membership. */
export function inferOrganizationRole(
  organization: Organization,
  user: User | null,
): OrganizationRole | null {
  if (!user) return null;
  if (organization.owner_id === user.id) return "owner";
  return "member";
}

export function canCreateMonitor(role: OrganizationRole | null): boolean {
  return role === "owner" || role === "admin" || role === "member";
}

export function canDeleteMonitor(role: OrganizationRole | null): boolean {
  return role === "owner" || role === "admin";
}

export function canManageMembers(role: OrganizationRole | null): boolean {
  return role === "owner" || role === "admin";
}

export function canDeleteOrganization(role: OrganizationRole | null): boolean {
  return role === "owner";
}
