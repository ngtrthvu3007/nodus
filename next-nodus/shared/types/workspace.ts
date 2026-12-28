export type WorkspaceRole = "owner" | "member";

// isPersonal: the API refuses to delete it or add members to it.
export interface WorkspaceSummary {
  id: string;
  name: string;
  role: WorkspaceRole;
  isPersonal: boolean;
}

export interface WorkspaceMember {
  userId: string;
  email: string;
  role: WorkspaceRole;
}

export interface WorkspaceNameRequest {
  name: string;
}

export interface AddMemberRequest {
  email: string;
  role: WorkspaceRole;
}

export interface ChangeMemberRoleRequest {
  role: WorkspaceRole;
}
