"use client";

import { useMutation, useQueryClient } from "@tanstack/react-query";
import { useRouter } from "next/navigation";
import { requestPasswordReset, resendVerificationEmail, resetPassword, verifyEmail } from "@/api";
import { PAGE_ROUTES } from "@/shared/constants";
import { CURRENT_USER_KEY } from "../lib/currentUser";

// The user (if signed in on this browser) is now verified: GET /me again lets SessionGate open the app.
export const useVerifyEmail = () => {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: verifyEmail,
    onSuccess: () => queryClient.invalidateQueries({ queryKey: CURRENT_USER_KEY }),
  });
};

export const useResendVerificationEmail = () => useMutation({ mutationFn: resendVerificationEmail });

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
