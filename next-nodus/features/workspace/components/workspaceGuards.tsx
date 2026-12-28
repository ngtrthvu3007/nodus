"use client";

import { Button, Result } from "antd";
import Link from "next/link";
import type { ReactNode } from "react";
import { PAGE_ROUTES } from "@/shared/constants";
import { useCurrentWorkspace, useRememberLastWorkspace } from "../hooks";

export const WorkspaceOnly = ({ children }: { children: ReactNode }) => {
  const { current } = useCurrentWorkspace();
  return current ? children : null;
};

// One message instead of every panel failing on its own.
export const WorkspacePageGate = ({ children }: { children: ReactNode }) => {
  const { workspaceId, current } = useCurrentWorkspace();
  useRememberLastWorkspace();

  if (!workspaceId || current) return children;

  return (
    <Result
      status="404"
      title="Workspace not found"
      subTitle="It does not exist, or you are not a member of it."
      extra={
        <Link href={PAGE_ROUTES.home}>
          <Button type="primary">Go to my workspaces</Button>
        </Link>
      }
    />
  );
};
