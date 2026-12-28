import { API_ERROR_CODE } from "@/shared/constants";
import { ApiError, hasErrorCode } from "@/shared/libs/httpClient";

export const CURRENT_USER_KEY = ["currentUser"];

export const isUnauthenticated = (error: unknown) => error instanceof ApiError && error.status === 401;

export const isEmailNotVerified = (error: unknown) => hasErrorCode(error, API_ERROR_CODE.emailNotVerified);
