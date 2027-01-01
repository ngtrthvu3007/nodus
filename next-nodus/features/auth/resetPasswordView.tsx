"use client";

import { Button, Input, Typography } from "antd";
import Link from "next/link";
import { Suspense } from "react";
import { Controller } from "react-hook-form";
import { FormField } from "@/shared/components";
import { PAGE_ROUTES } from "@/shared/constants";
import { AuthCard } from "./components";
import { useResetPasswordForm } from "./hooks";
import { PASSWORD_LENGTH_HINT } from "./lib/authSchemas";

const TITLE = "Choose a new password";

const PASSWORD_HINT = `${PASSWORD_LENGTH_HINT} You will be signed out everywhere and your access tokens revoked.`;

const ResetPasswordContent = () => {
  const form = useResetPasswordForm();

  if (form.isLinkInvalid) {
    return (
      <AuthCard title="This link does not work">
        <Typography.Text className="text-center text-ui text-fg-muted">
          The link is invalid, has expired or was already used. If you reloaded this page, open the link in your email
          again.
        </Typography.Text>
        <Link href={PAGE_ROUTES.forgotPassword} className="text-center">
          Get a new link
        </Link>
      </AuthCard>
    );
  }

  return (
    <AuthCard title={TITLE}>
      <form noValidate onSubmit={form.submit} className="flex flex-col gap-4">
        <Controller
          name="password"
          control={form.control}
          render={({ field, fieldState }) => (
            <FormField label="New password" error={fieldState.error?.message} hint={PASSWORD_HINT}>
              {(control) => <Input.Password {...control} {...field} autoComplete="new-password" autoFocus />}
            </FormField>
          )}
        />

        <Button type="primary" htmlType="submit" block disabled={!form.isReady} loading={form.isSubmitting}>
          Change password
        </Button>
      </form>
    </AuthCard>
  );
};

// useSearchParams needs Suspense to keep the rest of the page prerendered.
export const ResetPasswordView = () => (
  <Suspense fallback={<AuthCard title={TITLE}>{null}</AuthCard>}>
    <ResetPasswordContent />
  </Suspense>
);
