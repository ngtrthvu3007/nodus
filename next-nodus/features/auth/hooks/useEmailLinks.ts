"use client";

import { useMutation, useQueryClient } from "@tanstack/react-query";
import { useRouter } from "next/navigation";
import { requestPasswordReset, resendVerificationEmail, resetPassword, verifyEmail } from "@/api";
import { API_ERROR_CODE, PAGE_ROUTES } from "@/shared/constants";
import { useToast } from "@/shared/hooks";
import { hasErrorCode } from "@/shared/libs/httpClient";
import { CURRENT_USER_KEY } from "../lib/currentUser";

// The user (if signed in on this browser) is now verified: GET /me again lets SessionGate open the app.
export const useVerifyEmail = () => {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: verifyEmail,
    onSuccess: () => queryClient.invalidateQueries({ queryKey: CURRENT_USER_KEY }),
  });
};

// Emails a new verification link to the signed-in user and says so in a toast. Already verified (in another tab):
// GET /me again, which opens the app or shows "already verified". Too many resends (429) show the API's "try again
// later" in a toast.
export const useResendVerificationEmail = (email: string) => {
  const toast = useToast();
  const queryClient = useQueryClient();
  const mutation = useMutation({ mutationFn: resendVerificationEmail });

  const send = () =>
    mutation.mutate(undefined, {
      onSuccess: () => toast.success(`We sent a new link to ${email}.`),
      onError: (error) => {
        if (hasErrorCode(error, API_ERROR_CODE.alreadyVerified)) {
          void queryClient.invalidateQueries({ queryKey: CURRENT_USER_KEY });
          return;
        }

        toast.error(error);
      },
    });

  return { send, isSending: mutation.isPending };
};

export const useRequestPasswordReset = () => useMutation({ mutationFn: requestPasswordReset });

// The API ended every session of the account: nothing cached belongs to a signed-in user anymore.
export const useResetPassword = () => {
  const queryClient = useQueryClient();
  const router = useRouter();

  return useMutation({
    mutationFn: resetPassword,
    onSuccess: () => {
      queryClient.clear();
      router.replace(PAGE_ROUTES.login);
    },
  });
};
