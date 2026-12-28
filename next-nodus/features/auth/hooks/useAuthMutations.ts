"use client";

import { useMutation, useQueryClient } from "@tanstack/react-query";
import { useRouter } from "next/navigation";
import { login, logout, register } from "@/api";
import { PAGE_ROUTES } from "@/shared/constants";
import type { User } from "@/shared/types";
import { AUTH_MODE, type AuthMode } from "../lib/authMode";
import { CURRENT_USER_KEY } from "../lib/currentUser";

const SIGN_IN_REQUESTS = {
  [AUTH_MODE.login]: login,
  [AUTH_MODE.register]: register,
};

// "/" fetches GET /me itself; invalidating here would show "no workspace" until it returns.
const useOpenWorkspace = () => {
  const queryClient = useQueryClient();
  const router = useRouter();

  return (user: User) => {
    queryClient.clear();
    queryClient.setQueryData(CURRENT_USER_KEY, user);
    router.replace(PAGE_ROUTES.home);
  };
};

export const useSignIn = (mode: AuthMode) => {
  const openWorkspace = useOpenWorkspace();
  return useMutation({ mutationFn: SIGN_IN_REQUESTS[mode], onSuccess: openWorkspace });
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
