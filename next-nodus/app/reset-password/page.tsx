import type { Metadata } from "next";
import { ResetPasswordView } from "@/features/auth";

// no-referrer: the address holds the link's token until the page takes it out.
export const metadata: Metadata = { title: "Choose a new password", referrer: "no-referrer" };

const ResetPasswordPage = () => <ResetPasswordView />;

export default ResetPasswordPage;
