"use client";

import { Input, Modal } from "antd";
import { Controller } from "react-hook-form";
import { FormField } from "@/shared/components";
import { useCreateWorkspaceForm } from "../hooks";

type CreateWorkspaceDialogProps = {
  open: boolean;
  onClose: () => void;
};

export const CreateWorkspaceDialog = ({ open, onClose }: CreateWorkspaceDialogProps) => {
  const form = useCreateWorkspaceForm(onClose);

  return (
    <Modal
      open={open}
      title="New workspace"
      okText="Create"
      confirmLoading={form.isSubmitting}
      onOk={form.submit}
      onCancel={form.close}
      destroyOnHidden>
      <form noValidate onSubmit={form.submit} className="pt-2">
        <Controller
          name="name"
          control={form.control}
          render={({ field, fieldState }) => (
            <FormField label="Name" error={fieldState.error?.message}>
              {(control) => <Input {...control} {...field} autoFocus placeholder="Team docs" />}
            </FormField>
          )}
        />
      </form>
    </Modal>
  );
};
