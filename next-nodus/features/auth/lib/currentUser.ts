import { API_ERROR_CODE } from "@/shared/constants";
import { ApiError } from "@/shared/libs/httpClient";

export const CURRENT_USER_KEY = ["currentUser"];

// 401 means no session or an ended one; the API answers it on every route except the public ones (login, register,
// emailed links).
export const isUnauthenticated = (error: unknown) => error instanceof ApiError && error.status === 401;

export const hasErrorCode = (error: unknown, code: string): error is ApiError =>
  error instanceof ApiError && error.code === code;

// The account's email is not verified (anymore): GET /me then tells SessionGate to show the verify screen.
export const isEmailNotVerified = (error: unknown) => hasErrorCode(error, API_ERROR_CODE.emailNotVerified);
