"use client";

import { zodResolver } from "@hookform/resolvers/zod";
import { useForm } from "react-hook-form";
import { useToast } from "@/shared/hooks";
import { forgotPasswordSchema } from "../lib/authSchemas";
import { useRequestPasswordReset } from "./useEmailLinks";

export const useForgotPasswordForm = () => {
  const toast = useToast();
  const request = useRequestPasswordReset();

  const { control, handleSubmit, formState } = useForm({
    resolver: zodResolver(forgotPasswordSchema),
    defaultValues: { email: "" },
  });

  const submit = handleSubmit((values) => request.mutate(values, { onError: toast.error }));

  // The API answers the same for every email, so `sentTo` only means the request went through.
  const sentTo = request.isSuccess ? request.variables.email : undefined;

  return { control, submit, isReady: formState.isReady, sentTo, isSubmitting: request.isPending };
};
