"use client";

import { Input, Modal } from "antd";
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
      onOk={() => form.submit()}
      onCancel={form.close}
      destroyOnHidden>
      <form noValidate onSubmit={form.submit} className="pt-2">
        <FormField label="Name" error={form.error}>
          {(control) => (
            <Input
              {...control}
              autoFocus
              placeholder="Team docs"
              value={form.name}
              onChange={(event) => form.onNameChange(event.target.value)}
            />
          )}
        </FormField>
      </form>
    </Modal>
  );
};
