"use client";

import { Button, Input } from "antd";
import Link from "next/link";
import { Suspense } from "react";
import { FormField } from "@/shared/components";
import { PAGE_ROUTES } from "@/shared/constants";
import { AuthCard } from "./components";
import { useResetPasswordForm } from "./hooks";

const TITLE = "Choose a new password";

const PASSWORD_HINT = "12 to 64 characters. You will be signed out everywhere and your access tokens revoked.";

const ResetPasswordContent = () => {
  const form = useResetPasswordForm();

  if (form.isLinkInvalid) {
    return (
      <AuthCard title="This link does not work">
        <p className="text-center text-ui text-fg-muted">
          The link is invalid, has expired or was already used. If you reloaded this page, open the link in your email
          again.
        </p>
        <Link href={PAGE_ROUTES.forgotPassword} className="text-center">
          Get a new link
        </Link>
      </AuthCard>
    );
  }

  return (
    <AuthCard title={TITLE}>
      <form noValidate onSubmit={form.submit} className="flex flex-col gap-4">
        <FormField label="New password" error={form.passwordError} hint={PASSWORD_HINT}>
          {(control) => (
            <Input.Password
              {...control}
              autoComplete="new-password"
              autoFocus
              value={form.password}
              onChange={(event) => form.onPasswordChange(event.target.value)}
            />
          )}
        </FormField>

        <Button type="primary" htmlType="submit" block loading={form.isSubmitting}>
          Change password
        </Button>
      </form>
    </AuthCard>
  );
};

// useSearchParams (the link's token) renders on the client only: Suspense keeps the rest of the page prerendered.
export const ResetPasswordView = () => (
  <Suspense fallback={<AuthCard title={TITLE}>{null}</AuthCard>}>
    <ResetPasswordContent />
  </Suspense>
);
