import { API_ROUTES } from "@/shared/constants";
import { httpClient } from "@/shared/libs/httpClient";
import type {
  CredentialsRequest,
  ForgotPasswordRequest,
  ResetPasswordRequest,
  User,
  VerifyEmailRequest,
} from "@/shared/types";

// Register and login set the nodus_session cookie; httpClient sends it back with every call.
export const register = (request: CredentialsRequest) => httpClient.post<User>(API_ROUTES.register, request);

export const login = (request: CredentialsRequest) => httpClient.post<User>(API_ROUTES.login, request);

export const logout = () => httpClient.post<void>(API_ROUTES.logout);

// signal: lets the client cancel the request; not an API parameter.
export const getCurrentUser = (signal?: AbortSignal) => httpClient.get<User>(API_ROUTES.currentUser, { signal });

export const verifyEmail = (request: VerifyEmailRequest) => httpClient.post<void>(API_ROUTES.verifyEmail, request);

export const resendVerificationEmail = () => httpClient.post<void>(API_ROUTES.resendVerification);

// Answers 204 whether the email has an account or not.
export const requestPasswordReset = (request: ForgotPasswordRequest) =>
  httpClient.post<void>(API_ROUTES.forgotPassword, request);

// Ends every session and revokes every access token of the account.
export const resetPassword = (request: ResetPasswordRequest) => httpClient.post<void>(API_ROUTES.resetPassword, request);
