"use client";

import { useState, type FormEvent } from "react";
import { z } from "zod";
import { API_ERROR_CODE } from "@/shared/constants";
import { useToast } from "@/shared/hooks";
import { toFieldErrors } from "@/shared/libs/fieldErrors";
import { ApiError } from "@/shared/libs/httpClient";
import { AUTH_MODE, type AuthMode } from "../lib/authMode";
import { useSignIn } from "./useAuthMutations";

const emailSchema = z.email("Enter a valid email.");

// Counted in characters, as the API does, so an accented letter counts once.
const newPasswordSchema = z.string().refine((password) => {
  const length = [...password].length;
  return length >= 12 && length <= 64;
}, "Use 12 to 64 characters.");

const SCHEMAS = {
  [AUTH_MODE.login]: z.object({ email: emailSchema, password: z.string().min(1, "Enter your password.") }),
  [AUTH_MODE.register]: z.object({ email: emailSchema, password: newPasswordSchema }),
};

type FieldErrors = { email?: string; password?: string };

// On register the email and length are already checked here, so the API's invalid_params is a password it refuses
// (a common one): shown under the field so it stays visible while the user changes it.
const isRejectedPassword = (mode: AuthMode, error: unknown): error is ApiError =>
  mode === AUTH_MODE.register && error instanceof ApiError && error.code === API_ERROR_CODE.invalidParams;

// Other API errors (wrong password, email taken, too many attempts) show in a toast, like every other form; their
// message is written for people. Field errors stay under their field.
export const useAuthForm = (mode: AuthMode) => {
  const toast = useToast();
  const mutation = useSignIn(mode);

  const [email, setEmail] = useState("");
  const [password, setPassword] = useState("");
  const [fieldErrors, setFieldErrors] = useState<FieldErrors>({});

  const showApiError = (error: unknown) => {
    if (isRejectedPassword(mode, error)) {
      setFieldErrors({ password: error.message });
      return;
    }

    toast.error(error);
  };

  const submit = (event: FormEvent) => {
    event.preventDefault();

    const result = SCHEMAS[mode].safeParse({ email: email.trim(), password });
    if (!result.success) {
      setFieldErrors(toFieldErrors(result.error.issues));
      return;
    }

    setFieldErrors({});
    mutation.mutate(result.data, { onError: showApiError });
  };

  const onEmailChange = (value: string) => {
    setEmail(value);
    setFieldErrors((errors) => ({ ...errors, email: undefined }));
  };

  const onPasswordChange = (value: string) => {
    setPassword(value);
    setFieldErrors((errors) => ({ ...errors, password: undefined }));
  };

  return {
    email,
    password,
    fieldErrors,
    onEmailChange,
    onPasswordChange,
    submit,
    isSubmitting: mutation.isPending,
  };
};
