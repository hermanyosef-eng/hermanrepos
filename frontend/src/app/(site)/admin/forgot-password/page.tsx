import { ForgotPasswordForm } from "@/components/ForgotPasswordForm";
import { PRIVATE, titled } from "@/lib/meta";

// Hanya ditautkan dari halaman login admin.
export const generateMetadata = titled("forgotPassword", PRIVATE);

export default function AdminForgotPasswordPage() {
  return <ForgotPasswordForm admin />;
}
