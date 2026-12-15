"use client";

import { Button, Spin } from "antd";
import { useRouter } from "next/navigation";
import { Suspense } from "react";
import { API_ERROR_CODE, PAGE_ROUTES } from "@/shared/constants";
import { useToast } from "@/shared/hooks";
import { AuthCard } from "./components";
import { VERIFY_STATUS, useCurrentUser, useResendVerificationEmail, useVerifyEmailLink } from "./hooks";
import { hasErrorCode } from "./lib/currentUser";

const TITLES = {
  [VERIFY_STATUS.pending]: "Verifying your email",
  [VERIFY_STATUS.verified]: "Email verified",
  [VERIFY_STATUS.invalidLink]: "This link does not work",
  [VERIFY_STATUS.failed]: "Could not verify your email",
};

const MESSAGE_CLASS = "text-center text-ui text-fg-muted";

// What a link that does not work leads to depends on who is signed in on this browser: a new link needs a session.
const NewLinkAction = () => {
  const router = useRouter();
  const toast = useToast();
  const { data: user, refetch } = useCurrentUser();
  const resend = useResendVerificationEmail();

  if (user?.emailVerified) {
    return (
      <>
        <p className={MESSAGE_CLASS}>Your email is already verified.</p>
        <Button type="primary" block onClick={() => router.replace(PAGE_ROUTES.home)}>
          Continue to Nodus
        </Button>
      </>
    );
  }

  if (!user) {
    return (
      <Button type="primary" block onClick={() => router.replace(PAGE_ROUTES.login)}>
        Sign in to get a new link
      </Button>
    );
  }

  const sendLink = () =>
    resend.mutate(undefined, {
      onSuccess: () => toast.success(`We sent a new link to ${user.email}.`),
      // Verified meanwhile: GET /me again turns this into "already verified".
      onError: (error) => {
        if (hasErrorCode(error, API_ERROR_CODE.alreadyVerified)) void refetch();
        else toast.error(error);
      },
    });

  return (
    <Button type="primary" block loading={resend.isPending} onClick={sendLink}>
      Send a new link
    </Button>
  );
};

const VerifyEmailContent = () => {
  const router = useRouter();
  const { status, retry } = useVerifyEmailLink();
  const { data: user } = useCurrentUser();

  return (
    <AuthCard title={TITLES[status]}>
      {status === VERIFY_STATUS.pending && <Spin className="self-center" />}

      {status === VERIFY_STATUS.verified && (
        <>
          <p className={MESSAGE_CLASS}>You can now use Nodus.</p>
          <Button type="primary" block onClick={() => router.replace(user ? PAGE_ROUTES.home : PAGE_ROUTES.login)}>
            {user ? "Continue to Nodus" : "Sign in"}
          </Button>
        </>
      )}

      {status === VERIFY_STATUS.invalidLink && (
        <>
          <p className={MESSAGE_CLASS}>The link is invalid, has expired or was already used.</p>
          <NewLinkAction />
        </>
      )}

      {status === VERIFY_STATUS.failed && (
        <>
          <p className={MESSAGE_CLASS}>Check your connection and try again.</p>
          <Button type="primary" block onClick={retry}>
            Try again
          </Button>
        </>
      )}
    </AuthCard>
  );
};

// useSearchParams (the link's token) renders on the client only: Suspense keeps the rest of the page prerendered.
export const VerifyEmailView = () => (
  <Suspense fallback={<AuthCard title={TITLES[VERIFY_STATUS.pending]}>{null}</AuthCard>}>
    <VerifyEmailContent />
  </Suspense>
);
