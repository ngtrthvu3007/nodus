import type { WorkspaceRole } from "@/shared/types";

export const WORKSPACE_ROLE = {
  owner: "owner",
  member: "member",
} as const satisfies Record<string, WorkspaceRole>;

export const ROLE_LABEL = {
  owner: "Owner",
  member: "Member",
} satisfies Record<WorkspaceRole, string>;

export const ROLE_OPTIONS = Object.values(WORKSPACE_ROLE).map((role) => ({ value: role, label: ROLE_LABEL[role] }));

// Same limit as the API.
export const MAX_WORKSPACE_NAME_LENGTH = 100;
