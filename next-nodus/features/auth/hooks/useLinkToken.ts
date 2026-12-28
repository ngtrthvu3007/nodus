"use client";

import { usePathname, useSearchParams } from "next/navigation";
import { useEffect, useState } from "react";

const TOKEN_PARAM = "token";

// Taken out of the address bar so the token stays out of the history.
// State, because replaceState also updates useSearchParams.
export const useLinkToken = () => {
  const searchParams = useSearchParams();
  const pathname = usePathname();
  const [token] = useState(() => searchParams.get(TOKEN_PARAM) ?? "");

  useEffect(() => {
    if (token) window.history.replaceState(null, "", pathname);
  }, [token, pathname]);

  return token;
};
