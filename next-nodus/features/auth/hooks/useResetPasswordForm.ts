"use client";

import { zodResolver } from "@hookform/resolvers/zod";
import { useForm } from "react-hook-form";
import { API_ERROR_CODE } from "@/shared/constants";
import { useToast } from "@/shared/hooks";
import { hasErrorCode } from "@/shared/libs/httpClient";
import { resetPasswordSchema } from "../lib/authSchemas";
import { useResetPassword } from "./useEmailLinks";
import { useLinkToken } from "./useLinkToken";

const RESET_DONE_MESSAGE = "Password changed. You were signed out everywhere and your access tokens were revoked.";

export const useResetPasswordForm = () => {
  const token = useLinkToken();
  const toast = useToast();
  const reset = useResetPassword();

  const { control, handleSubmit, formState } = useForm({
    resolver: zodResolver(resetPasswordSchema),
    defaultValues: { password: "" },
  });

  const isLinkRejected = hasErrorCode(reset.error, API_ERROR_CODE.invalidToken);

  const showApiError = (error: unknown) => {
    // The view replaces the form with "This link does not work".
    if (hasErrorCode(error, API_ERROR_CODE.invalidToken)) return;

    toast.error(error);
  };

  const submit = handleSubmit(({ password }) =>
    reset.mutate({ token, password }, { onSuccess: () => toast.success(RESET_DONE_MESSAGE), onError: showApiError }),
  );

  return { control, submit, isReady: formState.isReady, isLinkInvalid: !token || isLinkRejected, isSubmitting: reset.isPending };
};
