"use client";

import { LogOutIcon } from "lucide-react";
import { Button, Tooltip } from "antd";
import { useToast } from "@/shared/hooks";
import { useLogout } from "../hooks";

type AccountMenuProps = {
  email: string;
};

// Signed-in email and the sign-out button, at the bottom of the sidebar. SessionGate renders it only once the
// user is known, and passes the email.
export const AccountMenu = ({ email }: AccountMenuProps) => {
  const toast = useToast();
  const logout = useLogout();

  const signOut = () => logout.mutate(undefined, { onError: toast.error });

  return (
    <div className="flex min-w-0 items-center gap-1">
      <span className="min-w-0 truncate text-ui-sm text-fg-muted" title={email}>
        {email}
      </span>
      <Tooltip title="Sign out">
        <Button
          size="small"
          type="text"
          aria-label="Sign out"
          loading={logout.isPending}
          icon={<LogOutIcon className="size-4" />}
          onClick={signOut}
        />
      </Tooltip>
    </div>
  );
};
