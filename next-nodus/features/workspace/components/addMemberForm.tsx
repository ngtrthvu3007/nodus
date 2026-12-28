"use client";

import { Button, Input, Select } from "antd";
import { FormField } from "@/shared/components";
import { ROLE_OPTIONS } from "@/shared/constants";
import { useAddMemberForm } from "../hooks";

export const AddMemberForm = ({ workspaceId }: { workspaceId: string }) => {
  const form = useAddMemberForm(workspaceId);

  return (
    // items-start: an error under the email must not move the role and the button.
    <form noValidate onSubmit={form.submit}>
      <div className="flex flex-wrap items-start gap-2">
        <FormField label="Email of the person to add" isLabelHidden error={form.error} className="min-w-56 flex-1">
          {(control) => (
            <Input
              {...control}
              type="email"
              placeholder="teammate@example.com"
              value={form.email}
              onChange={(event) => form.onEmailChange(event.target.value)}
            />
          )}
        </FormField>
        <Select
          aria-label="Role"
          value={form.role}
          options={ROLE_OPTIONS}
          onChange={form.onRoleChange}
          className="w-28"
        />
        <Button type="primary" htmlType="submit" loading={form.isSubmitting}>
          Add
        </Button>
      </div>
    </form>
  );
};
