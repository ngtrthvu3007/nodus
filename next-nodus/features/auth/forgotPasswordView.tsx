"use client";

import { Button, Input, Typography } from "antd";
import Link from "next/link";
import { Controller } from "react-hook-form";
import { FormField } from "@/shared/components";
import { PAGE_ROUTES } from "@/shared/constants";
import { AuthCard } from "./components";
import { useForgotPasswordForm } from "./hooks";

const MESSAGE_CLASS = "text-center text-ui text-fg-muted";

// The API does not say whether the email has an account.
const SentMessage = ({ email }: { email: string }) => (
  <Typography.Text className={MESSAGE_CLASS}>
    If an account uses <Typography.Text strong>{email}</Typography.Text>, we sent it a link to choose a new password.
    The link expires in 1 hour.
  </Typography.Text>
);

export const ForgotPasswordView = () => {
  const form = useForgotPasswordForm();

  return (
    <AuthCard title={form.sentTo ? "Check your email" : "Forgot your password?"}>
      {form.sentTo ? (
        <SentMessage email={form.sentTo} />
      ) : (
        <form noValidate onSubmit={form.submit} className="flex flex-col gap-4">
          <Typography.Text className={MESSAGE_CLASS}>
            Enter the email of your account. We will send you a link to choose a new password.
          </Typography.Text>

          <Controller
            name="email"
            control={form.control}
            render={({ field, fieldState }) => (
              <FormField label="Email" error={fieldState.error?.message}>
                {(control) => <Input {...control} {...field} type="email" autoComplete="email" autoFocus />}
              </FormField>
            )}
          />

          <Button type="primary" htmlType="submit" block disabled={!form.isReady} loading={form.isSubmitting}>
            Send link
          </Button>
        </form>
      )}

      <Typography.Text className="text-center text-ui-sm text-fg-muted">
        Remembered it? <Link href={PAGE_ROUTES.login}>Sign in</Link>
      </Typography.Text>
    </AuthCard>
  );
};
