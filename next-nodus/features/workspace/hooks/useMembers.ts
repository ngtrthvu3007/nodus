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

// Changing a role can change the signed-in user's own role, which GET /me holds.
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

// Also how a member leaves: removing their own user id. Leaving refreshes nothing: the caller goes to "/", which
// fetches GET /me again and waits for it; refreshing here would show "not found" on the page being left.
// Removing someone else does not change the signed-in user's role, so only the member list is refreshed.
export const useRemoveMember = (workspaceId: string) => {
  const queryClient = useQueryClient();

  return useMutation({
    // isSelf is not sent: the caller already knows whether the row is the signed-in user.
    mutationFn: ({ userId }: { userId: string; isSelf: boolean }) => removeMember(workspaceId, userId),
    onSuccess: (_result, { isSelf }) => {
      if (isSelf) return;
      return queryClient.invalidateQueries({ queryKey: [MEMBERS_KEY, workspaceId] });
    },
  });
};
