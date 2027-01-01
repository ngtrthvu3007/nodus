"use client";

import { Button, Input, Typography } from "antd";
import Link from "next/link";
import { Controller } from "react-hook-form";
import { FormField } from "@/shared/components";
import { PAGE_ROUTES } from "@/shared/constants";
import { AuthCard } from "./components";
import { useAuthForm } from "./hooks";
import { AUTH_MODE, PASSWORD_LENGTH_HINT, type AuthMode } from "./lib/authSchemas";

const TEXT_BY_MODE = {
  [AUTH_MODE.login]: {
    title: "Sign in to Nodus",
    submit: "Sign in",
    passwordHint: undefined,
    switchText: "No account yet?",
    switchLink: "Create one",
    switchHref: PAGE_ROUTES.register,
  },
  [AUTH_MODE.register]: {
    title: "Create your account",
    submit: "Create account",
    passwordHint: `${PASSWORD_LENGTH_HINT} A long phrase is easy to remember.`,
    switchText: "Already have an account?",
    switchLink: "Sign in",
    switchHref: PAGE_ROUTES.login,
  },
};

export const AuthView = ({ mode }: { mode: AuthMode }) => {
  const form = useAuthForm(mode);
  const text = TEXT_BY_MODE[mode];

  return (
    <AuthCard title={text.title}>
      <form noValidate onSubmit={form.submit} className="flex flex-col gap-4">
        <Controller
          name="email"
          control={form.control}
          render={({ field, fieldState }) => (
            <FormField label="Email" error={fieldState.error?.message}>
              {(control) => <Input {...control} {...field} type="email" autoComplete="email" autoFocus />}
            </FormField>
          )}
        />

        <Controller
          name="password"
          control={form.control}
          render={({ field, fieldState }) => (
            <FormField label="Password" error={fieldState.error?.message} hint={text.passwordHint}>
              {(control) => (
                <Input.Password
                  {...control}
                  {...field}
                  autoComplete={mode === AUTH_MODE.login ? "current-password" : "new-password"}
                />
              )}
            </FormField>
          )}
        />

        {mode === AUTH_MODE.login && (
          <Link href={PAGE_ROUTES.forgotPassword} className="self-end text-ui-sm">
            Forgot password?
          </Link>
        )}

        {/* Before hydration the browser would submit the form itself and put the password in the URL. */}
        <Button type="primary" htmlType="submit" block disabled={!form.isReady} loading={form.isSubmitting}>
          {text.submit}
        </Button>
      </form>

      <Typography.Text className="text-center text-ui-sm text-fg-muted">
        {text.switchText} <Link href={text.switchHref}>{text.switchLink}</Link>
      </Typography.Text>
    </AuthCard>
  );
};
