"use client";

import { useRouter } from "next/navigation";
import { useEffect } from "react";
import { useWorkspaceId } from "./useWorkspaceId";

// An old or copied link can carry another workspace's id.
export const useWorkspaceRedirect = (nodeWorkspaceId: string | undefined, buildHref: (workspaceId: string) => string) => {
  const router = useRouter();
  const workspaceId = useWorkspaceId();
  const isWrongWorkspace = nodeWorkspaceId !== undefined && nodeWorkspaceId !== workspaceId;

  useEffect(() => {
    if (isWrongWorkspace) router.replace(buildHref(nodeWorkspaceId));
  }, [isWrongWorkspace, nodeWorkspaceId, buildHref, router]);

  return isWrongWorkspace;
};
