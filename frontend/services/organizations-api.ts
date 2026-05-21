import { apiRequest } from "@/services/api-client";
import type {
  AddOrganizationMemberRequest,
  CreateOrganizationRequest,
  MessageResponse,
  Organization,
  OrganizationMember,
} from "@/types/api";

export function listOrganizations(token: string) {
  return apiRequest<{ organizations: Organization[] }>("/organizations", {
    token,
  });
}

export function createOrganization(token: string, payload: CreateOrganizationRequest) {
  return apiRequest<{ organization: Organization }>("/organizations", {
    method: "POST",
    token,
    body: payload,
  });
}

export function deleteOrganization(token: string, orgId: string) {
  return apiRequest<MessageResponse>(`/organizations/${orgId}`, {
    method: "DELETE",
    token,
  });
}

export function addOrganizationMember(
  token: string,
  orgId: string,
  payload: AddOrganizationMemberRequest,
) {
  return apiRequest<{ member: OrganizationMember }>(`/organizations/${orgId}/members`, {
    method: "POST",
    token,
    body: payload,
  });
}
