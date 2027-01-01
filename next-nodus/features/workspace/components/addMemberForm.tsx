"use client";

import { Button, Input, Select } from "antd";
import { Controller } from "react-hook-form";
import { FormField } from "@/shared/components";
import { ROLE_OPTIONS } from "@/shared/constants";
import { useAddMemberForm } from "../hooks";

export const AddMemberForm = ({ workspaceId }: { workspaceId: string }) => {
  const form = useAddMemberForm(workspaceId);

  return (
    // items-start: an error under the email must not move the role and the button.
    <form noValidate onSubmit={form.submit}>
      <div className="flex flex-wrap items-start gap-2">
        <Controller
          name="email"
          control={form.control}
          render={({ field, fieldState }) => (
            <FormField
              label="Email of the person to add"
              isLabelHidden
              error={fieldState.error?.message}
              className="min-w-56 flex-1">
              {(control) => <Input {...control} {...field} type="email" placeholder="teammate@example.com" />}
            </FormField>
          )}
        />
        <Controller
          name="role"
          control={form.control}
          render={({ field }) => <Select {...field} aria-label="Role" options={ROLE_OPTIONS} className="w-28" />}
        />
        <Button type="primary" htmlType="submit" loading={form.isSubmitting}>
          Add
        </Button>
      </div>
    </form>
  );
};
