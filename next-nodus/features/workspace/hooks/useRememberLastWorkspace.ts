"use client";

import { useEffect } from "react";
import { setLastWorkspaceId } from "../lib/lastWorkspace";
import { useCurrentWorkspace } from "./useCurrentWorkspace";

export const useRememberLastWorkspace = () => {
  const { current } = useCurrentWorkspace();

  useEffect(() => {
    if (current) setLastWorkspaceId(current.id);
  }, [current]);
};
