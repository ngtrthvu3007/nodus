import type { Metadata } from "next";
import { ForgotPasswordView } from "@/features/auth";

export const metadata: Metadata = { title: "Forgot your password?" };

const ForgotPasswordPage = () => <ForgotPasswordView />;

export default ForgotPasswordPage;
