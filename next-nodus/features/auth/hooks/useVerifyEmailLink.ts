"use client";

import { useEffect, useRef } from "react";
import { API_ERROR_CODE } from "@/shared/constants";
import { hasErrorCode } from "@/shared/libs/httpClient";
import { useVerifyEmail } from "./useEmailLinks";
import { useLinkToken } from "./useLinkToken";

export const VERIFY_STATUS = {
  pending: "pending",
  verified: "verified",
  // No token, or the API answered invalid_token: unknown, expired or already used.
  invalidLink: "invalidLink",
  // Any other failure (no connection, server error): the link may still work.
  failed: "failed",
} as const;

export type VerifyStatus = (typeof VERIFY_STATUS)[keyof typeof VERIFY_STATUS];

const getStatus = (token: string, verify: ReturnType<typeof useVerifyEmail>): VerifyStatus => {
  if (!token || hasErrorCode(verify.error, API_ERROR_CODE.invalidToken)) return VERIFY_STATUS.invalidLink;
  if (verify.isError) return VERIFY_STATUS.failed;
  if (verify.isSuccess) return VERIFY_STATUS.verified;

  return VERIFY_STATUS.pending;
};

// Sends the link's token once, as the page opens.
export const useVerifyEmailLink = () => {
  const token = useLinkToken();
  const verify = useVerifyEmail();
  const { mutate } = verify;
  const hasSent = useRef(false);

  useEffect(() => {
    // Strict Mode runs effects twice in development: a second call would find the link already used.
    if (!token || hasSent.current) return;
    hasSent.current = true;
    mutate({ token });
  }, [token, mutate]);

  return {
    status: getStatus(token, verify),
    retry: () => mutate({ token }),
  };
};
