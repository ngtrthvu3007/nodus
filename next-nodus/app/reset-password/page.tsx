import type { Metadata } from "next";
import { ResetPasswordView } from "@/features/auth";

// no-referrer: the URL holds the link's token.
export const metadata: Metadata = { title: "Choose a new password", referrer: "no-referrer" };

const ResetPasswordPage = () => <ResetPasswordView />;

export default ResetPasswordPage;
