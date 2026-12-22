"use client";

import { usePathname, useSearchParams } from "next/navigation";
import { useEffect, useState } from "react";

const TOKEN_PARAM = "token";

// The token of an emailed link (?token=…), read once. It is then taken out of the address bar so it stays out of the
// history; replaceState also updates useSearchParams, hence the state.
export const useLinkToken = () => {
  const searchParams = useSearchParams();
  const pathname = usePathname();
  const [token] = useState(() => searchParams.get(TOKEN_PARAM) ?? "");

  useEffect(() => {
    if (token) window.history.replaceState(null, "", pathname);
  }, [token, pathname]);

  return token;
};
