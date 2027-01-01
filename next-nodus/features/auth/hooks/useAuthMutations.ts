"use client";

import { useMutation, useQueryClient } from "@tanstack/react-query";
import { useRouter } from "next/navigation";
import { login, logout, register } from "@/api";
import { PAGE_ROUTES } from "@/shared/constants";
import { AUTH_MODE, type AuthMode } from "../lib/authSchemas";
import { CURRENT_USER_KEY } from "../lib/currentUser";

export const useLoginOrRegister = (mode: AuthMode) => {
  const queryClient = useQueryClient();
  const router = useRouter();

  return useMutation({
    mutationFn: mode === AUTH_MODE.login ? login : register,

    onSuccess: (user) => {
      queryClient.clear();
      queryClient.setQueryData(CURRENT_USER_KEY, user);
      router.replace(PAGE_ROUTES.home);
    },
  });
};

export const useLogout = () => {
  const queryClient = useQueryClient();
  const router = useRouter();

  return useMutation({
    mutationFn: logout,

    onSuccess: () => {
      queryClient.clear();
      router.replace(PAGE_ROUTES.login);
    },
  });
};
