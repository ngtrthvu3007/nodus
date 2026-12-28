import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { addMember, changeMemberRole, getMembers, removeMember } from "@/api";
import { CURRENT_USER_KEY } from "@/features/auth";
import type { AddMemberRequest, WorkspaceRole } from "@/shared/types";

const MEMBERS_KEY = "members";

export const useMembers = (workspaceId: string) =>
  useQuery({
    queryKey: [MEMBERS_KEY, workspaceId],
    queryFn: ({ signal }) => getMembers(workspaceId, signal),
  });

// The signed-in user's own role may change, and GET /me holds it.
const useRefreshMembers = (workspaceId: string) => {
  const queryClient = useQueryClient();

  return () =>
    Promise.all([
      queryClient.invalidateQueries({ queryKey: [MEMBERS_KEY, workspaceId] }),
      queryClient.invalidateQueries({ queryKey: CURRENT_USER_KEY }),
    ]);
};

export const useAddMember = (workspaceId: string) => {
  const refreshMembers = useRefreshMembers(workspaceId);

  return useMutation({
    mutationFn: (request: AddMemberRequest) => addMember(workspaceId, request),
    onSuccess: refreshMembers,
  });
};

export const useChangeMemberRole = (workspaceId: string) => {
  const refreshMembers = useRefreshMembers(workspaceId);

  return useMutation({
    mutationFn: ({ userId, role }: { userId: string; role: WorkspaceRole }) =>
      changeMemberRole(workspaceId, userId, { role }),
    onSuccess: refreshMembers,
  });
};

// Leaving refreshes nothing: it would show "not found" on the page being left. "/" fetches GET /me again.
export const useRemoveMember = (workspaceId: string) => {
  const queryClient = useQueryClient();

  return useMutation({
    // isSelf is not sent to the API.
    mutationFn: ({ userId }: { userId: string; isSelf: boolean }) => removeMember(workspaceId, userId),
    onSuccess: (_result, { isSelf }) => {
      if (isSelf) return;
      return queryClient.invalidateQueries({ queryKey: [MEMBERS_KEY, workspaceId] });
    },
  });
};
