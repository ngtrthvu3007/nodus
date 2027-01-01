"use client";

import { Alert, Input, Modal, Radio, Typography } from "antd";
import { Controller } from "react-hook-form";
import { FormField } from "@/shared/components";
import { TOKEN_SCOPE, TOKEN_SCOPE_LABEL } from "@/shared/constants";
import type { CreatedToken } from "@/shared/types";
import { useCreateTokenForm } from "../hooks";

const SCOPE_OPTIONS = Object.values(TOKEN_SCOPE).map((scope) => ({ value: scope, label: TOKEN_SCOPE_LABEL[scope] }));

// Shown once: the API keeps only its hash.
const CreatedTokenNotice = ({ created }: { created: CreatedToken }) => (
  <div className="flex flex-col gap-3 pt-2">
    <Alert type="warning" showIcon title="Copy this token now. You will not be able to see it again." />
    <Typography.Paragraph copyable={{ text: created.token }} code className="break-all">
      {created.token}
    </Typography.Paragraph>
    <p className="text-ui-sm text-fg-muted">
      Send it as <code>Authorization: Bearer &lt;token&gt;</code>. It works in every workspace you are a member of.
    </p>
  </div>
);

type CreateTokenDialogProps = {
  open: boolean;
  onClose: () => void;
};

export const CreateTokenDialog = ({ open, onClose }: CreateTokenDialogProps) => {
  const form = useCreateTokenForm(onClose);
  const { created } = form;

  return (
    <Modal
      open={open}
      title={created ? `Token "${created.name}" created` : "New access token"}
      okText={created ? "Done" : "Create token"}
      confirmLoading={form.isSubmitting}
      onOk={created ? form.close : form.submit}
      onCancel={form.close}
      cancelButtonProps={{ hidden: Boolean(created) }}
      destroyOnHidden>
      {created ? (
        <CreatedTokenNotice created={created} />
      ) : (
        <form noValidate onSubmit={form.submit} className="flex flex-col gap-4 pt-2">
          <Controller
            name="name"
            control={form.control}
            render={({ field, fieldState }) => (
              <FormField label="Name" error={fieldState.error?.message}>
                {(control) => <Input {...control} {...field} autoFocus placeholder="claude-code" />}
              </FormField>
            )}
          />

          <div className="flex flex-col gap-1">
            <span id="token-access" className="text-ui-sm font-medium">
              Access
            </span>
            <Controller
              name="scope"
              control={form.control}
              render={({ field }) => <Radio.Group {...field} aria-labelledby="token-access" options={SCOPE_OPTIONS} />}
            />
          </div>

          <Controller
            name="password"
            control={form.control}
            render={({ field, fieldState }) => (
              <FormField label="Your password" error={fieldState.error?.message}>
                {(control) => <Input.Password {...control} {...field} autoComplete="current-password" />}
              </FormField>
            )}
          />
        </form>
      )}
    </Modal>
  );
};
