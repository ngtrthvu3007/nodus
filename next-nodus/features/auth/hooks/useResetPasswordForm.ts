"use client";

import { useState, type FormEvent } from "react";
import { API_ERROR_CODE } from "@/shared/constants";
import { useToast } from "@/shared/hooks";
import { hasErrorCode } from "@/shared/libs/httpClient";
import { newPasswordSchema } from "../lib/authSchemas";
import { useResetPassword } from "./useEmailLinks";
import { useLinkToken } from "./useLinkToken";

const RESET_DONE_MESSAGE = "Password changed. You were signed out everywhere and your access tokens were revoked.";

export const useResetPasswordForm = () => {
  const token = useLinkToken();
  const toast = useToast();
  const reset = useResetPassword();
  const [password, setPassword] = useState("");
  const [passwordError, setPasswordError] = useState<string>();

  const showApiError = (error: unknown) => {
    if (hasErrorCode(error, API_ERROR_CODE.invalidToken)) return;

    if (hasErrorCode(error, API_ERROR_CODE.invalidParams)) {
      setPasswordError(error.message);
      return;
    }

    toast.error(error);
  };

  const submit = (event: FormEvent) => {
    event.preventDefault();

    const result = newPasswordSchema.safeParse(password);
    if (!result.success) {
      setPasswordError(result.error.issues[0]?.message);
      return;
    }

    setPasswordError(undefined);
    reset.mutate(
      { token, password: result.data },
      {
        onSuccess: () => toast.success(RESET_DONE_MESSAGE),
        onError: showApiError,
      },
    );
  };

  const onPasswordChange = (value: string) => {
    setPassword(value);
    setPasswordError(undefined);
  };

  return {
    isLinkInvalid: !token || hasErrorCode(reset.error, API_ERROR_CODE.invalidToken),
    password,
    passwordError,
    onPasswordChange,
    submit,
    isSubmitting: reset.isPending,
  };
};
