import type { WorkspaceSummary } from "./workspace";

export interface User {
  id: string;
  email: string;
  emailVerified: boolean;
  workspaces?: WorkspaceSummary[];
}

export interface CredentialsRequest {
  email: string;
  password: string;
}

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
