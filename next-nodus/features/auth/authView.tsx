"use client";

import { Button, Input } from "antd";
import Link from "next/link";
import { FormField } from "@/shared/components";
import { PAGE_ROUTES } from "@/shared/constants";
import { AuthCard } from "./components";
import { useAuthForm } from "./hooks";
import { AUTH_MODE, type AuthMode } from "./lib/authMode";

const COPY = {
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
    passwordHint: "12 to 64 characters. A long phrase is easy to remember.",
    switchText: "Already have an account?",
    switchLink: "Sign in",
    switchHref: PAGE_ROUTES.login,
  },
};

type AuthViewProps = {
  mode: AuthMode;
};

export const AuthView = ({ mode }: AuthViewProps) => {
  const form = useAuthForm(mode);
  const copy = COPY[mode];

  return (
    <AuthCard title={copy.title}>
      <form noValidate onSubmit={form.submit} className="flex flex-col gap-4">
        <FormField label="Email" error={form.fieldErrors.email}>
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

        <FormField label="Password" error={form.fieldErrors.password} hint={copy.passwordHint}>
          {(control) => (
            <Input.Password
              {...control}
              autoComplete={mode === AUTH_MODE.login ? "current-password" : "new-password"}
              value={form.password}
              onChange={(event) => form.onPasswordChange(event.target.value)}
            />
          )}
        </FormField>

        {mode === AUTH_MODE.login && (
          <Link href={PAGE_ROUTES.forgotPassword} className="self-end text-ui-sm">
            Forgot password?
          </Link>
        )}

        <Button type="primary" htmlType="submit" block loading={form.isSubmitting}>
          {copy.submit}
        </Button>
      </form>

      <p className="text-center text-ui-sm text-fg-muted">
        {copy.switchText} <Link href={copy.switchHref}>{copy.switchLink}</Link>
      </p>
    </AuthCard>
  );
};
