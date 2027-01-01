"use client";

import { zodResolver } from "@hookform/resolvers/zod";
import { useForm } from "react-hook-form";
import { useToast } from "@/shared/hooks";
import { AUTH_SCHEMAS, type AuthMode } from "../lib/authSchemas";
import { useLoginOrRegister } from "./useAuthMutations";

export const useAuthForm = (mode: AuthMode) => {
  const toast = useToast();
  const mutation = useLoginOrRegister(mode);

  const { control, handleSubmit, formState } = useForm({
    resolver: zodResolver(AUTH_SCHEMAS[mode]),
    defaultValues: { email: "", password: "" },
  });

  const submit = handleSubmit((values) => mutation.mutate(values, { onError: toast.error }));

  return { control, submit, isReady: formState.isReady, isSubmitting: mutation.isPending };
};
