"use client";

import { useParams } from "next/navigation";

export const useWorkspaceId = (): string => useParams<{ workspaceId?: string }>().workspaceId ?? "";
