import type { ReactNode } from "react";
import { NodusLogo } from "@/shared/components";

const CARD_CLASS = "flex w-full max-w-sm flex-col gap-6 rounded-lg border border-border-muted bg-surface p-8 shadow-sm";

type AuthCardProps = {
  title: string;
  children: ReactNode;
};

// The centered card of the pages shown outside the app: sign in, register, emailed links, the verify screen.
export const AuthCard = ({ title, children }: AuthCardProps) => (
  <div className="flex min-h-screen items-center justify-center bg-canvas px-4">
    <div className={CARD_CLASS}>
      <div className="flex flex-col items-center gap-3">
        <NodusLogo className="size-10" />
        <h1 className="text-center text-h3 font-semibold">{title}</h1>
      </div>
      {children}
    </div>
  </div>
);
