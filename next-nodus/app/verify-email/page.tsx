import type { Metadata } from "next";
import { VerifyEmailView } from "@/features/auth";

// no-referrer: the address holds the link's token until the page takes it out.
export const metadata: Metadata = { title: "Verify email", referrer: "no-referrer" };

const VerifyEmailPage = () => <VerifyEmailView />;

export default VerifyEmailPage;
