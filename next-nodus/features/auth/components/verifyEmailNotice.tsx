"use client";

import { Button } from "antd";
import { useToast } from "@/shared/hooks";
import { useCurrentUser, useLogout, useResendVerificationEmail } from "../hooks";
import { AuthCard } from "./authCard";

type VerifyEmailNoticeProps = {
  email: string;
};

// Shown by SessionGate instead of the app while the email is not verified: the API refuses every other route then.
export const VerifyEmailNotice = ({ email }: VerifyEmailNoticeProps) => {
  const toast = useToast();
  const resend = useResendVerificationEmail(email);
  const logout = useLogout();
  const { refetch, isFetching } = useCurrentUser();

  const signOut = () => logout.mutate(undefined, { onError: toast.error });

  return (
    <AuthCard title="Verify your email">
      <p className="text-center text-ui text-fg-muted">
        We sent a link to <span className="font-semibold text-fg">{email}</span>. Open it to start using Nodus. The
        link expires in 24 hours.
      </p>

      <div className="flex flex-col gap-2">
        <Button type="primary" block loading={resend.isSending} onClick={resend.send}>
          Send a new link
        </Button>
        <Button block loading={isFetching} onClick={() => void refetch()}>
          I have verified my email
        </Button>
        <Button type="link" block loading={logout.isPending} onClick={signOut}>
          Sign out
        </Button>
      </div>
    </AuthCard>
  );
};
