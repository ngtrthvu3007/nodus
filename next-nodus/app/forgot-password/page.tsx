import type { Metadata } from "next";
import { ForgotPasswordView } from "@/features/auth";

export const metadata: Metadata = { title: "Reset password" };

const ForgotPasswordPage = () => <ForgotPasswordView />;

export default ForgotPasswordPage;
