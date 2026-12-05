export type WorkspaceRole = "owner" | "member";

// A workspace as one of its members sees it, with that member's role (GET /me, GET /workspaces).
// isPersonal: the owner's own workspace made at sign-up; the API refuses to delete it or add members to it.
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

// Create and rename take the same body.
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
