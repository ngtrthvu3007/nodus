"use client";

import { useState, type FormEvent } from "react";
import { z } from "zod";
import { API_ERROR_CODE } from "@/shared/constants";
import { useToast } from "@/shared/hooks";
import { hasErrorCode, type ApiError } from "@/shared/libs/httpClient";
import { toFieldErrors } from "@/shared/utils";
import { AUTH_MODE, type AuthMode } from "../lib/authMode";
import { emailSchema, newPasswordSchema } from "../lib/authSchemas";
import { useSignIn } from "./useAuthMutations";

const SCHEMAS = {
  [AUTH_MODE.login]: z.object({ email: emailSchema, password: z.string().min(1, "Enter your password.") }),
  [AUTH_MODE.register]: z.object({ email: emailSchema, password: newPasswordSchema }),
};

type FieldErrors = { email?: string; password?: string };

// The email and length are already checked here, so invalid_params means a password the API refuses.
const isRejectedPassword = (mode: AuthMode, error: unknown): error is ApiError =>
  mode === AUTH_MODE.register && hasErrorCode(error, API_ERROR_CODE.invalidParams);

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
