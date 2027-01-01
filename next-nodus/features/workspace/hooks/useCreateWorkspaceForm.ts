"use client";

import { zodResolver } from "@hookform/resolvers/zod";
import { useRouter } from "next/navigation";
import { useForm } from "react-hook-form";
import { PAGE_ROUTES } from "@/shared/constants";
import { useToast } from "@/shared/hooks";
import { workspaceFormSchema } from "../lib/workspaceName";
import { useCreateWorkspace } from "./useWorkspaceMutations";

export const useCreateWorkspaceForm = (onClose: () => void) => {
  const router = useRouter();
  const toast = useToast();
  const createWorkspace = useCreateWorkspace();

  const { control, handleSubmit, reset } = useForm({
    resolver: zodResolver(workspaceFormSchema),
    defaultValues: { name: "" },
  });

  const close = () => {
    reset();
    onClose();
  };

  const submit = handleSubmit((values) =>
    createWorkspace.mutate(values, {
      onError: toast.error,
      // GET /me is refreshed by now, so the new page finds its workspace.
      onSuccess: (created) => {
        close();
        router.push(PAGE_ROUTES.workspace(created.id));
      },
    }),
  );

  return { control, submit, close, isSubmitting: createWorkspace.isPending };
};
