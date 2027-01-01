"use client";

import { zodResolver } from "@hookform/resolvers/zod";
import { useForm, useWatch } from "react-hook-form";
import { useToast } from "@/shared/hooks";
import type { WorkspaceSummary } from "@/shared/types";
import { workspaceFormSchema } from "../lib/workspaceName";
import { useRenameWorkspace } from "./useWorkspaceMutations";

export const useRenameWorkspaceForm = (workspace: WorkspaceSummary) => {
  const toast = useToast();
  const renameWorkspace = useRenameWorkspace(workspace.id);

  const { control, handleSubmit } = useForm({
    resolver: zodResolver(workspaceFormSchema),
    defaultValues: { name: workspace.name },
  });
  const name = useWatch({ control, name: "name" });

  const submit = handleSubmit((values) =>
    renameWorkspace.mutate(values, {
      onError: toast.error,
      onSuccess: (renamed) => toast.success(`Renamed to ${renamed.name}`),
    }),
  );

  return {
    control,
    submit,
    isUnchanged: name.trim() === workspace.name,
    isSubmitting: renameWorkspace.isPending,
  };
};
