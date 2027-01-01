"use client";

import { zodResolver } from "@hookform/resolvers/zod";
import { useForm } from "react-hook-form";
import { z } from "zod";
import { TOKEN_SCOPE } from "@/shared/constants";
import { useToast } from "@/shared/hooks";
import { useCreateToken } from "./useTokens";

const MAX_TOKEN_NAME_LENGTH = 100;

// Same rules as the API.
const tokenSchema = z.object({
  name: z
    .string()
    .trim()
    .min(1, "Enter a name.")
    .max(MAX_TOKEN_NAME_LENGTH, `Name can be at most ${MAX_TOKEN_NAME_LENGTH} characters.`),
  scope: z.enum(TOKEN_SCOPE),
  password: z.string().min(1, "Enter your password."),
});

// `created` stays until the dialog closes: the token can be shown only once.
export const useCreateTokenForm = (onClose: () => void) => {
  const toast = useToast();
  const createToken = useCreateToken();

  const { control, handleSubmit, reset } = useForm({
    resolver: zodResolver(tokenSchema),
    defaultValues: { name: "", scope: TOKEN_SCOPE.read, password: "" },
  });

  const close = () => {
    reset();
    createToken.reset();
    onClose();
  };

  const submit = handleSubmit((values) =>
    createToken.mutate(values, { onError: toast.error, onSuccess: () => reset() }),
  );

  return { control, submit, close, created: createToken.data, isSubmitting: createToken.isPending };
};
