"use client";

import { zodResolver } from "@hookform/resolvers/zod";
import { useForm } from "react-hook-form";
import { z } from "zod";
import { WORKSPACE_ROLE } from "@/shared/constants";
import { useToast } from "@/shared/hooks";
import { useAddMember } from "./useMembers";

const addMemberSchema = z.object({
  email: z.string().trim().pipe(z.email("Enter a valid email.")),
  role: z.enum(WORKSPACE_ROLE),
});

export const useAddMemberForm = (workspaceId: string) => {
  const toast = useToast();
  const addMember = useAddMember(workspaceId);

  const { control, handleSubmit, reset } = useForm({
    resolver: zodResolver(addMemberSchema),
    defaultValues: { email: "", role: WORKSPACE_ROLE.member },
  });

  const submit = handleSubmit((values) =>
    addMember.mutate(values, {
      onError: toast.error,
      onSuccess: (member) => {
        toast.success(`Added ${member.email}`);
        reset();
      },
    }),
  );

  return { control, submit, isSubmitting: addMember.isPending };
};
