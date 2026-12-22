"use client";

import { Button, Input } from "antd";
import Link from "next/link";
import { FormField } from "@/shared/components";
import { PAGE_ROUTES } from "@/shared/constants";
import { AuthCard } from "./components";
import { useForgotPasswordForm } from "./hooks";

const MESSAGE_CLASS = "text-center text-ui text-fg-muted";

export const ForgotPasswordView = () => {
  const form = useForgotPasswordForm();

  return (
    <AuthCard title="Reset your password">
      {form.sentTo ? (
        // The same message whether the email has an account or not: the API does not tell either.
        <p className={MESSAGE_CLASS}>
          If an account uses <span className="font-semibold text-fg">{form.sentTo}</span>, we sent it a link to choose a
          new password. The link expires in 1 hour.
        </p>
      ) : (
        <form noValidate onSubmit={form.submit} className="flex flex-col gap-4">
          <p className={MESSAGE_CLASS}>Enter the email of your account. We will send you a link to choose a new password.</p>

          <FormField label="Email" error={form.emailError}>
            {(control) => (
              <Input
                {...control}
                type="email"
                autoComplete="email"
                autoFocus
                value={form.email}
                onChange={(event) => form.onEmailChange(event.target.value)}
              />
            )}
          </FormField>

          <Button type="primary" htmlType="submit" block loading={form.isSubmitting}>
            Send link
          </Button>
        </form>
      )}

      <p className="text-center text-ui-sm text-fg-muted">
        Remembered it? <Link href={PAGE_ROUTES.login}>Sign in</Link>
      </p>
    </AuthCard>
  );
};
