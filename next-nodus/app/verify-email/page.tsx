import type { Metadata } from "next";
import { VerifyEmailView } from "@/features/auth";

// no-referrer: the URL holds the link's token.
export const metadata: Metadata = { title: "Verify email", referrer: "no-referrer" };

const VerifyEmailPage = () => <VerifyEmailView />;

export default VerifyEmailPage;
