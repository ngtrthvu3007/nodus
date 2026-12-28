import { readStorage, writeStorage } from "@/shared/utils";

const LAST_WORKSPACE_KEY = "nodus:last-workspace";

export const getLastWorkspaceId = () => readStorage(LAST_WORKSPACE_KEY);

export const setLastWorkspaceId = (workspaceId: string) => writeStorage(LAST_WORKSPACE_KEY, workspaceId);
