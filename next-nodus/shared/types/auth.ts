import type { WorkspaceSummary } from "./workspace";

// GET /me: the user and the workspaces they belong to. Register and login answer the user without workspaces.
// emailVerified false: every API route but /me, logout and resend answers 403 email_not_verified.
export interface User {
  id: string;
  email: string;
  emailVerified: boolean;
  workspaces?: WorkspaceSummary[];
}

// Register and login take the same body.
export interface CredentialsRequest {
  email: string;
  password: string;
}

// The token comes from an emailed link.
export interface VerifyEmailRequest {
  token: string;
}

export interface ForgotPasswordRequest {
  email: string;
}

export interface ResetPasswordRequest {
  token: string;
  password: string;
}
