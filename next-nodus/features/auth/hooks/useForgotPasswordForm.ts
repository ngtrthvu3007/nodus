"use client";

import { useState, type FormEvent } from "react";
import { useToast } from "@/shared/hooks";
import { emailSchema } from "../lib/authSchemas";
import { useRequestPasswordReset } from "./useEmailLinks";

// The API answers the same for every email, so the page does too: `sentTo` says only that the request went through.
// Too many requests (429) or no connection show in a toast.
export const useForgotPasswordForm = () => {
  const toast = useToast();
  const request = useRequestPasswordReset();
  const [email, setEmail] = useState("");
  const [emailError, setEmailError] = useState<string>();
  const [sentTo, setSentTo] = useState<string>();

  const submit = (event: FormEvent) => {
    event.preventDefault();

    const result = emailSchema.safeParse(email.trim());
    if (!result.success) {
      setEmailError(result.error.issues[0]?.message);
      return;
    }

    setEmailError(undefined);
    request.mutate({ email: result.data }, { onSuccess: () => setSentTo(result.data), onError: toast.error });
  };

  const onEmailChange = (value: string) => {
    setEmail(value);
    setEmailError(undefined);
  };

  return { email, emailError, sentTo, onEmailChange, submit, isSubmitting: request.isPending };
};
