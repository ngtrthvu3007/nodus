import { API_ROUTES } from "@/shared/constants";
import { httpClient } from "@/shared/libs/httpClient";
import type {
  CredentialsRequest,
  ForgotPasswordRequest,
  ResetPasswordRequest,
  User,
  VerifyEmailRequest,
} from "@/shared/types";

export const register = (request: CredentialsRequest) => httpClient.post<User>(API_ROUTES.register, request);

export const login = (request: CredentialsRequest) => httpClient.post<User>(API_ROUTES.login, request);

export const logout = () => httpClient.post(API_ROUTES.logout);

export const getCurrentUser = (signal?: AbortSignal) => httpClient.get<User>(API_ROUTES.currentUser, { signal });

export const verifyEmail = (request: VerifyEmailRequest) => httpClient.post(API_ROUTES.verifyEmail, request);

export const resendVerificationEmail = () => httpClient.post(API_ROUTES.resendVerification);

export const requestPasswordReset = (request: ForgotPasswordRequest) =>
  httpClient.post(API_ROUTES.forgotPassword, request);

export const resetPassword = (request: ResetPasswordRequest) => httpClient.post(API_ROUTES.resetPassword, request);
